package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	manifestName = "tusakit.yaml"
	mcpName      = ".mcp.json"
)

func renderManifest(cfg spec) ([]byte, error) {
	cfg.Tool = version
	body, err := yaml.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	return append([]byte("# How TusaKit made this project. tusakit add reads and updates this file.\n"), body...), nil
}

// change is one file that add will write.
type change struct {
	outputFile
	isNew bool
}

// addBricks puts bricks into an existing project. It renders the project with
// and without them and merges only that difference, so the person's edits stay.
func addBricks(ctx context.Context, dir string, names []string, keepMine, dryRun bool, out io.Writer) error {
	before, err := readSpec(join(dir, manifestName))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no %s in %s; add works in projects made with TusaKit 0.3.0 or newer", manifestName, dir)
	}
	if err != nil {
		return err
	}
	if before, err = normalize(before); err != nil {
		return fmt.Errorf("%s: %w", manifestName, err)
	}
	wanted := []string{}
	for _, name := range names {
		if !contains(features, name) {
			return fmt.Errorf("unknown brick %q; run tusakit bricks to see them", name)
		}
		if before.Has(name) {
			fmt.Fprintf(out, "%s is already here.\n", name)
			continue
		}
		wanted = append(wanted, name)
	}
	if len(wanted) == 0 {
		return nil
	}
	after := before
	after.Features = append(append([]string{}, before.Features...), wanted...)
	if after, err = normalize(after); err != nil {
		return err
	}
	oldFiles, err := plan(before)
	if err != nil {
		return err
	}
	newFiles, err := plan(after)
	if err != nil {
		return err
	}
	base := map[string][]byte{}
	for _, file := range oldFiles {
		base[file.path] = file.data
	}

	changes := []change{}
	blocked := []string{}
	for _, file := range newFiles {
		old, known := base[file.path]
		if known && bytes.Equal(old, file.data) {
			continue
		}
		merged, isNew, err := mergeFile(ctx, dir, file, old)
		if err != nil {
			if !errors.Is(err, errConflict) {
				return err
			}
			blocked = append(blocked, file.path)
			if keepMine {
				file.path += ".tusakit-new"
				changes = append(changes, change{file, true})
			}
			continue
		}
		file.data = merged
		changes = append(changes, change{file, isNew})
	}
	if len(blocked) != 0 && !keepMine {
		why := "You edited the same lines this brick needs in:"
		if before.Tool != version {
			why = fmt.Sprintf("This project comes from TusaKit %s. Since then these files changed, here or in TusaKit %s:", before.Tool, version)
		}
		return fmt.Errorf("nothing was changed. %s\n  %s\nRun again with --keep-mine to keep your files and get the new ones beside them as .tusakit-new",
			why, strings.Join(blocked, "\n  "))
	}
	for _, c := range changes {
		verb := "update"
		if c.isNew {
			verb = "new   "
		}
		fmt.Fprintf(out, "  %s %s\n", verb, c.path)
	}
	if dryRun {
		return nil
	}
	// The manifest goes last, so an interrupted add can simply run again.
	manifest := 0
	for i, c := range changes {
		if c.path == manifestName {
			manifest = i
		}
	}
	changes = append(append(append([]change{}, changes[:manifest]...), changes[manifest+1:]...), changes[manifest])
	for _, c := range changes {
		if err := replaceFile(join(dir, filepath.FromSlash(c.path)), c.outputFile); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "Added %s.\n", strings.Join(wanted, ", "))
	for _, name := range wanted {
		guide := "docs/bricks/" + name + ".md"
		if _, err := os.Stat(join(dir, filepath.FromSlash(guide))); err == nil {
			fmt.Fprintf(out, "Read %s to use it.\n", guide)
		}
	}
	for _, path := range blocked {
		fmt.Fprintf(out, "Merge by hand: %s.tusakit-new into %s\n", path, path)
	}
	return nil
}

var errConflict = errors.New("conflict")

// mergeFile returns the contents to write for one generated file.
func mergeFile(ctx context.Context, dir string, file outputFile, old []byte) ([]byte, bool, error) {
	path := join(dir, filepath.FromSlash(file.path))
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("%s is not a regular file", path)
	}
	current, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if old != nil {
			// The person deleted this file on purpose.
			return nil, false, errConflict
		}
		return file.data, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	if file.path == manifestName {
		return file.data, false, nil
	}
	crlf := bytes.Contains(current, []byte("\r\n"))
	mine := bytes.ReplaceAll(current, []byte("\r\n"), []byte("\n"))
	var merged []byte
	switch {
	case bytes.Equal(mine, file.data), old != nil && bytes.Equal(mine, old):
		merged = file.data
	case file.path == "project.godot":
		if merged, err = mergeProject(mine, old, file.data); err != nil {
			return nil, false, err
		}
	case file.path == mcpName:
		if merged, err = mergeServers(mine, file.data); err != nil {
			return nil, false, err
		}
	case old == nil || bytes.IndexByte(mine, 0) >= 0:
		return nil, false, errConflict
	default:
		if merged, err = threeWay(ctx, mine, old, file.data); err != nil {
			return nil, false, err
		}
	}
	if crlf {
		merged = bytes.ReplaceAll(merged, []byte("\n"), []byte("\r\n"))
	}
	return merged, false, nil
}

// mergeServers adds the servers that are not in the person's .mcp.json yet and
// keeps the rest of the file as it means, also a server they changed.
func mergeServers(mine, theirs []byte) ([]byte, error) {
	var have, want map[string]any
	if json.Unmarshal(mine, &have) != nil || have == nil {
		return nil, errConflict
	}
	if err := json.Unmarshal(theirs, &want); err != nil {
		return nil, err
	}
	servers, ok := have["mcpServers"].(map[string]any)
	if !ok {
		if have["mcpServers"] != nil {
			return nil, errConflict
		}
		servers = map[string]any{}
		have["mcpServers"] = servers
	}
	changed := false
	for name, server := range want["mcpServers"].(map[string]any) {
		if _, exists := servers[name]; !exists {
			servers[name], changed = server, true
		}
	}
	if !changed {
		return mine, nil
	}
	data, err := json.MarshalIndent(have, "", "  ")
	return append(data, '\n'), err
}

func threeWay(ctx context.Context, mine, old, theirs []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "tusakit-merge-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	args := []string{"merge-file", "-p", "--quiet"}
	for i, data := range [][]byte{mine, old, theirs} {
		path := join(dir, string(rune('a'+i)))
		if err := os.WriteFile(path, data, 0600); err != nil {
			return nil, err
		}
		args = append(args, path)
	}
	merged, err := exec.CommandContext(ctx, "git", args...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 && exit.ExitCode() < 128 {
		return nil, errConflict
	}
	if err != nil {
		return nil, fmt.Errorf("git merge-file: %w", err)
	}
	return merged, nil
}

var (
	sectionLine = regexp.MustCompile(`^\[([^\]"]+)\]$`)
	keyLine     = regexp.MustCompile(`^([A-Za-z0-9_./-]+)=(.*)$`)
)

type setting struct{ section, key, text string }

// readProject splits project.godot into settings. A value runs until its
// brackets and quotes close, so the input map stays in one piece.
func readProject(data []byte) []setting {
	section := ""
	out := []setting{}
	lines := strings.Split(string(data), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		if match := sectionLine.FindStringSubmatch(line); match != nil {
			section = match[1]
			out = append(out, setting{section: section})
			continue
		}
		match := keyLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		text := line
		for !valueClosed(text) && i+1 < len(lines) {
			i++
			text += "\n" + lines[i]
		}
		out = append(out, setting{section, match[1], text})
	}
	return out
}

func valueClosed(text string) bool {
	depth, quoted := 0, false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case quoted && c == '\\':
			i++
		case c == '"':
			quoted = !quoted
		case quoted:
		case strings.IndexByte("([{", c) >= 0:
			depth++
		case strings.IndexByte(")]}", c) >= 0:
			depth--
		}
	}
	return depth <= 0 && !quoted
}

// mergeProject works by setting and not by line, because the editor sorts and
// rewrites project.godot each time it saves.
func mergeProject(mine, old, theirs []byte) ([]byte, error) {
	index := func(data []byte) map[[2]string]string {
		found := map[[2]string]string{}
		for _, s := range readProject(data) {
			if s.key != "" {
				found[[2]string{s.section, s.key}] = s.text
			}
		}
		return found
	}
	current, base := index(mine), index(old)
	text := strings.TrimRight(string(mine), "\n") + "\n"
	for _, s := range readProject(theirs) {
		id := [2]string{s.section, s.key}
		if s.key == "" || base[id] == s.text || current[id] == s.text {
			continue
		}
		have, exists := current[id]
		switch {
		case !exists:
			header := "[" + s.section + "]\n"
			if s.section == "" {
				text = s.text + "\n" + text
			} else if at := strings.Index("\n"+text, "\n"+header); at >= 0 {
				at += len(header)
				text = text[:at] + "\n" + s.text + "\n" + strings.TrimPrefix(text[at:], "\n")
			} else {
				text += "\n" + header + "\n" + s.text + "\n"
			}
		case squash(have) == squash(base[id]):
			text = strings.Replace(text, have+"\n", s.text+"\n", 1)
		default:
			return nil, errConflict
		}
	}
	return []byte(text), nil
}

func squash(text string) string { return strings.Join(strings.Fields(text), "") }

func replaceFile(path string, file outputFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	mode := file.mode
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	part := path + ".tusakit-part"
	if err := os.WriteFile(part, file.data, mode); err != nil {
		return err
	}
	if err := os.Rename(part, path); err != nil {
		os.Remove(part)
		return err
	}
	return nil
}
