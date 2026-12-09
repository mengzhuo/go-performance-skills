// Command check_links verifies relative links and GitHub-style anchors in the
// repository's Markdown files. Usage: go run ./scripts/check_links.go [root]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var linkRe = regexp.MustCompile(`\]\(([^)]+)\)`)
var headingRe = regexp.MustCompile(`(?m)^#{1,6}\s+(.*)$`)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	root, err := filepath.Abs(root)
	if err != nil {
		fail(err)
	}
	var files []string
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == ".git" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".md") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		fail(err)
	}
	anchors := map[string]map[string]bool{}
	text := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			fail(err)
		}
		text[f] = string(b)
		set := map[string]bool{}
		for _, m := range headingRe.FindAllStringSubmatch(string(b), -1) {
			set[slug(m[1])] = true
		}
		anchors[f] = set
	}
	bad := 0
	for _, f := range files {
		rel, _ := filepath.Rel(root, f)
		for _, m := range linkRe.FindAllStringSubmatch(text[f], -1) {
			target := strings.TrimSpace(m[1])
			target = strings.SplitN(target, " \"", 2)[0] // strip optional title
			if target == "" || strings.HasPrefix(target, "http://") ||
				strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			filePart, anchor, hasAnchor := strings.Cut(target, "#")
			dest := f
			if filePart != "" {
				dest = filepath.Join(filepath.Dir(f), filepath.FromSlash(filePart))
				if _, err := os.Stat(dest); err != nil {
					fmt.Printf("%s: missing file %q\n", rel, filePart)
					bad++
					continue
				}
				if !strings.HasSuffix(dest, ".md") {
					continue
				}
			}
			if hasAnchor && anchor != "" {
				set, ok := anchors[dest]
				if !ok {
					b, err := os.ReadFile(dest)
					if err != nil {
						bad++
						continue
					}
					set = map[string]bool{}
					for _, hm := range headingRe.FindAllStringSubmatch(string(b), -1) {
						set[slug(hm[1])] = true
					}
					anchors[dest] = set
				}
				if !set[anchor] {
					destRel, _ := filepath.Rel(root, dest)
					fmt.Printf("%s: missing anchor %q in %s\n", rel, anchor, destRel)
					bad++
				}
			}
		}
	}
	if bad > 0 {
		fmt.Printf("\n%d broken link(s)/anchor(s)\n", bad)
		os.Exit(1)
	}
	fmt.Printf("ok: %d markdown files, links and anchors resolved\n", len(files))
}

// slug mirrors GitHub's heading-anchor algorithm closely enough for this repo:
// lowercase, keep letters/digits/underscore/hyphen, spaces become hyphens.
func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '_' || r == '-':
			b.WriteRune(r)
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "check_links:", err)
	os.Exit(2)
}
