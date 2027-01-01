package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var languageCode = regexp.MustCompile(`^[a-z]{2,3}(?:_[A-Za-z0-9]{2,8})*$`)

// message is one text of a gettext catalog. note holds its comment lines.
type message struct{ note, id, text string }

const nameMessage = "Language name"

// readCatalog reads the plain messages of a catalog, in order. The header is
// the message without an id.
func readCatalog(data []byte) ([]message, error) {
	out := []message{}
	current := message{}
	field := (*string)(nil)
	open := false
	finish := func() {
		if open {
			out = append(out, current)
		}
		current, field, open = message{}, nil, false
	}
	for number, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		rest := line
		switch {
		case line == "":
			finish()
			continue
		case strings.HasPrefix(line, "#"):
			if open {
				finish()
			}
			current.note += line + "\n"
			continue
		case strings.HasPrefix(line, "msgid "):
			if open {
				finish()
			}
			open, field, rest = true, &current.id, strings.TrimPrefix(line, "msgid ")
		case strings.HasPrefix(line, "msgstr "):
			field, rest = &current.text, strings.TrimPrefix(line, "msgstr ")
		case !strings.HasPrefix(line, `"`):
			return nil, fmt.Errorf("line %d: plural forms and contexts are not supported here: %s", number+1, line)
		}
		text, err := strconv.Unquote(strings.TrimSpace(rest))
		if err != nil || field == nil {
			return nil, fmt.Errorf("line %d: %s", number+1, line)
		}
		*field += text
	}
	finish()
	return out, nil
}

func quotePo(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(text) + `"`
}

func writeCatalog(messages []message) []byte {
	parts := []string{}
	for _, m := range messages {
		if m.id == "" {
			part := m.note + "msgid \"\"\nmsgstr \"\"\n"
			for _, line := range strings.SplitAfter(m.text, "\n") {
				if line != "" {
					part += quotePo(line) + "\n"
				}
			}
			parts = append(parts, part)
			continue
		}
		parts = append(parts, m.note+"msgid "+quotePo(m.id)+"\nmsgstr "+quotePo(m.text)+"\n")
	}
	return []byte(strings.Join(parts, "\n"))
}

// addLanguage makes a catalog with every English line, or adds new lines to one
// that is there. Translations and lines that English no longer has stay.
func addLanguage(dir, code, name string, out io.Writer) error {
	code = strings.ReplaceAll(code, "-", "_")
	if !languageCode.MatchString(code) {
		return fmt.Errorf("%q is not a language code; use one such as hi, pt_BR or zh_Hant", code)
	}
	folder := join(dir, "assets", "i18n")
	source, err := os.ReadFile(join(folder, "en.po"))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no assets/i18n/en.po in %s; run tusakit add locale first", dir)
	}
	if err != nil {
		return err
	}
	english, err := readCatalog(source)
	if err != nil {
		return fmt.Errorf("en.po: %w", err)
	}
	path := join(folder, code+".po")
	mine := []message{}
	existing, err := os.ReadFile(path)
	if err == nil {
		if mine, err = readCatalog(existing); err != nil {
			return fmt.Errorf("%s.po: %w", code, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	at := map[string]int{}
	for i, m := range mine {
		at[m.id] = i
	}
	if _, ok := at[""]; !ok {
		mine = append([]message{{text: "Language: " + code + "\nMIME-Version: 1.0\nContent-Type: text/plain; charset=UTF-8\nContent-Transfer-Encoding: 8bit\n"}}, mine...)
		for id := range at {
			at[id]++
		}
		at[""] = 0
	}
	added := 0
	for _, m := range english {
		if _, ok := at[m.id]; !ok {
			at[m.id] = len(mine)
			mine = append(mine, message{note: m.note, id: m.id})
			added++
		}
	}
	if i, ok := at[nameMessage]; ok && name != "" {
		mine[i].text = name
	}
	empty := 0
	for _, m := range mine {
		if m.text == "" {
			empty++
		}
	}
	if err := replaceFile(path, outputFile{path, writeCatalog(mine), 0644}); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %d new lines, %d still to translate.\n", path, added, empty)
	if empty != 0 {
		fmt.Fprintf(out, "Until then those show in English. Keep marks such as %%d in each line.\n")
	}
	return nil
}
