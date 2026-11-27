package search

import (
	"github.com/sahilm/fuzzy"
	"github.com/tahxin/keepcli/internal/note"
)

type noteSource []note.Note

func (s noteSource) String(i int) string {
	return s[i].Title + " " + s[i].Content
}

func (s noteSource) Len() int {
	return len(s)
}

func FuzzyMatchNotes(notes []note.Note, pattern string) []note.Note {
	if pattern == "" {
		return notes
	}
	matches := fuzzy.FindFrom(pattern, noteSource(notes))
	res := make([]note.Note, 0, len(matches))
	for _, m := range matches {
		res = append(res, notes[m.Index])
	}
	return res
}
