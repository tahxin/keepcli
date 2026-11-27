package importjson

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tahxin/keepcli/internal/note"
	"github.com/tahxin/keepcli/internal/storage"
)

// ImportAllMarkdown reads a directory of .md files (produced by ExportAllMarkdown)
// and imports each as a note. If replace is true, existing notes with the same
// title are updated.
func ImportAllMarkdown(repo *storage.NoteRepository, srcDir string, replace bool) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("read directory %s: %w", srcDir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		path := filepath.Join(srcDir, e.Name())
		n, err := parseMarkdownNote(path)
		if err != nil {
			return fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		if replace {
			existing, err := findByTitle(repo, n.Title)
			if err != nil {
				return err
			}
			if existing != nil {
				n.ID = existing.ID
				if _, err := repo.Update(context.Background(), n); err != nil {
					return fmt.Errorf("update note %s: %w", n.Title, err)
				}
				continue
			}
		}
		if _, err := repo.Create(context.Background(), n); err != nil {
			return fmt.Errorf("create note %s: %w", n.Title, err)
		}
	}
	return nil
}

// parseMarkdownNote reads a single .md file and extracts title and content.
// Expected format (produced by ExportAllMarkdown):
//
//	# Title
//
//	**Reminder:** ...
//	**Labels:** ...
//	Content body...
//	## Checklist
//	- [x] item
//	- [ ] item
func parseMarkdownNote(path string) (note.Note, error) {
	f, err := os.Open(path)
	if err != nil {
		return note.Note{}, err
	}
	defer f.Close()

	var n note.Note
	n.Color = "default"

	scanner := bufio.NewScanner(f)
	var contentLines []string
	titleParsed := false
	inChecklist := false

	for scanner.Scan() {
		line := scanner.Text()

		// Parse title from first "# ..." line
		if !titleParsed && strings.HasPrefix(line, "# ") {
			n.Title = strings.TrimSpace(line[2:])
			titleParsed = true
			continue
		}

		// Parse labels metadata
		if strings.HasPrefix(line, "**Labels:** ") {
			labelsStr := strings.TrimPrefix(line, "**Labels:** ")
			for _, l := range strings.Split(labelsStr, ", ") {
				l = strings.TrimSpace(l)
				if l != "" {
					n.Labels = append(n.Labels, l)
				}
			}
			continue
		}

		// Skip reminder metadata (we don't parse it back to a time)
		if strings.HasPrefix(line, "**Reminder:** ") {
			continue
		}

		// Detect checklist section
		if line == "## Checklist" {
			inChecklist = true
			continue
		}

		if inChecklist {
			if strings.HasPrefix(line, "- [x] ") || strings.HasPrefix(line, "- [X] ") {
				// Completed checklist item — stored as content text
				contentLines = append(contentLines, line)
			} else if strings.HasPrefix(line, "- [ ] ") {
				contentLines = append(contentLines, line)
			} else if strings.TrimSpace(line) == "" {
				continue // skip blank lines in checklist
			} else {
				inChecklist = false
				contentLines = append(contentLines, line)
			}
			continue
		}

		contentLines = append(contentLines, line)
	}

	if err := scanner.Err(); err != nil {
		return note.Note{}, err
	}

	// Trim leading/trailing blank lines from content
	content := strings.TrimSpace(strings.Join(contentLines, "\n"))
	n.Content = content
	return n, nil
}
