package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var skillName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// Where AI tools keep the skills of the person.
func skillFolders() []string {
	folders := filepath.SplitList(os.Getenv("TUSAKIT_SKILLS"))
	if home, err := os.UserHomeDir(); err == nil {
		for _, tool := range []string{".claude", ".agents", ".codex"} {
			folders = append(folders, join(home, tool, "skills"))
		}
	}
	return folders
}

// findSkill takes a folder, or the name of a skill the person already has.
func findSkill(wanted string) (string, error) {
	tried := []string{wanted}
	if skillName.MatchString(wanted) {
		for _, folder := range skillFolders() {
			tried = append(tried, join(folder, wanted))
		}
	}
	for _, path := range tried {
		if info, err := os.Stat(join(path, "SKILL.md")); err == nil && info.Mode().IsRegular() {
			return filepath.Abs(path)
		}
	}
	return "", fmt.Errorf("no SKILL.md found in:\n  %s\nGive the folder of the skill", strings.Join(tried, "\n  "))
}

// readSkill reads a skill folder. Links and hidden files stay behind, so that
// nothing from outside the folder and no key file comes along.
func readSkill(source string) ([]outputFile, error) {
	// A skill is often linked into ~/.claude/skills.
	root, err := filepath.EvalSymlinks(source)
	if err != nil {
		return nil, err
	}
	files := []outputFile{}
	total := int64(0)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if total += info.Size(); total > 20<<20 {
			return fmt.Errorf("%s is larger than 20 MB", source)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		mode := fs.FileMode(0644)
		if info.Mode()&0111 != 0 {
			mode = 0755
		}
		files = append(files, outputFile{filepath.ToSlash(name), data, mode})
		return err
	})
	return files, err
}

// addSkill copies a person's own skill into a project, for every AI tool.
func addSkill(dir, wanted string, update bool, out io.Writer) error {
	if _, err := os.Stat(join(dir, "project.godot")); err != nil {
		return fmt.Errorf("%s is not a Godot project", dir)
	}
	source, err := findSkill(wanted)
	if err != nil {
		return err
	}
	name := filepath.Base(source)
	if !skillName.MatchString(name) {
		return fmt.Errorf("the folder name %q is not a skill name", name)
	}
	files, err := readSkill(source)
	if err != nil {
		return err
	}
	targets := []string{join(dir, ".agents", "skills", name), join(dir, ".claude", "skills", name)}
	for _, target := range targets {
		if same, err := filepath.Abs(target); err == nil && same == source {
			return fmt.Errorf("%s is already in this project", name)
		}
		if update {
			continue
		}
		for _, file := range files {
			have, err := os.ReadFile(join(target, filepath.FromSlash(file.path)))
			if err == nil && !bytes.Equal(have, file.data) {
				return fmt.Errorf("%s is already here and differs; run again with --update to replace its files", target)
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	for _, target := range targets {
		for _, file := range files {
			if err := replaceFile(join(target, filepath.FromSlash(file.path)), file); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, "Added the skill %s from %s (%d files).\n", name, source, len(files))
	fmt.Fprintf(out, "It is part of the project now. If the skill is private, keep the repository private, or put these lines in .gitignore:\n  /.agents/skills/%s/\n  /.claude/skills/%s/\n", name, name)
	return nil
}
