package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxArchiveSize int64 = 2 << 30
const maxUnpackedSize uint64 = 6 << 30

func editorSuffix(goos, arch string) (string, error) {
	switch goos + "/" + arch {
	case "windows/amd64":
		return "win64.exe.zip", nil
	case "windows/arm64":
		return "windows_arm64.exe.zip", nil
	case "linux/amd64":
		return "linux.x86_64.zip", nil
	case "linux/arm64":
		return "linux.arm64.zip", nil
	case "darwin/arm64", "darwin/amd64":
		return "macos.universal.zip", nil
	}
	return "", fmt.Errorf("editor installer does not support %s/%s", goos, arch)
}

func installEditor(ctx context.Context, opts cliArgs, out io.Writer) error {
	tag := opts.values["godot-version"]
	if !releaseTag.MatchString(tag) {
		return errors.New("install-editor requires an exact --godot-version tag")
	}
	suffix, err := editorSuffix(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	const releases = "https://github.com/godotengine/godot-builds/releases/download/"
	base := opts.values["out"]
	if base == "" {
		base = join(".tools", "godot")
	}
	archives := []struct{ filename, digest, folder string }{
		{"Godot_v" + tag + "_" + suffix, opts.values["editor-sha256"], "editor"},
		{"Godot_v" + tag + "_export_templates.tpz", opts.values["templates-sha256"], "export_templates"},
	}
	for _, item := range archives {
		if raw, err := hex.DecodeString(item.digest); err != nil || len(raw) != sha256.Size {
			return fmt.Errorf("a SHA-256 digest is required for %s", item.filename)
		}
	}
	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}
	client := &http.Client{Timeout: 12 * time.Minute}
	err = stageDirectory(base, tag, func(stage string) error {
		for _, item := range archives {
			fmt.Fprintln(out, "Downloading", item.filename)
			archive := join(stage, item.filename)
			if err := downloadChecked(ctx, client, releases+tag+"/"+item.filename, archive, item.digest); err != nil {
				return err
			}
			if err := unpackZip(archive, join(stage, item.folder)); err != nil {
				return fmt.Errorf("unpack %s: %w", item.filename, err)
			}
			if err := os.Remove(archive); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Installed editor and templates in", join(base, tag))
	return nil
}

func downloadChecked(ctx context.Context, client *http.Client, url, path, expected string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, response.Status)
	}
	if response.ContentLength > maxArchiveSize {
		return errors.New("archive exceeds download size limit")
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	hash := sha256.New()
	count, copyErr := io.Copy(io.MultiWriter(f, hash), io.LimitReader(response.Body, maxArchiveSize+1))
	if err := errors.Join(copyErr, f.Close()); err != nil {
		return err
	}
	if count > maxArchiveSize {
		return errors.New("archive exceeds download size limit")
	}
	if !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), expected) {
		return fmt.Errorf("SHA-256 mismatch for %s", filepath.Base(path))
	}
	return nil
}

func unpackZip(archive, dest string) error {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	var total uint64
	for _, entry := range z.File {
		if entry.UncompressedSize64 > maxUnpackedSize-total {
			return errors.New("archive exceeds expanded size limit")
		}
		total += entry.UncompressedSize64
		name := filepath.FromSlash(entry.Name)
		if !filepath.IsLocal(name) || strings.ContainsAny(entry.Name, "\\:") {
			return fmt.Errorf("invalid archive path %q", entry.Name)
		}
		target := join(dest, name)
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if !entry.Mode().IsRegular() {
			return fmt.Errorf("unsupported archive entry %q", entry.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := unpackFile(entry, target); err != nil {
			return err
		}
	}
	return nil
}

func unpackFile(entry *zip.File, target string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	mode := entry.Mode().Perm() | 0644
	if strings.Contains(target, ".app"+string(os.PathSeparator)+"Contents"+string(os.PathSeparator)+"MacOS"+string(os.PathSeparator)) ||
		strings.HasSuffix(target, ".x86_64") || strings.HasSuffix(target, ".arm64") {
		mode |= 0111
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, source)
	return errors.Join(copyErr, file.Close())
}
