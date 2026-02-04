package org

import (
	"testing"

	"github.com/zk-org/zk/internal/util"
	"github.com/zk-org/zk/internal/util/test/assert"
)

func TestParseNoteContentAt(t *testing.T) {
	parser := NewParser(&util.NullLogger)

	content := `#+TITLE: My Note
#+FILETAGS: :tag1:tag2:

Some text with a link [[file:other.org][Other note]].
`

	note, err := parser.ParseNoteContentAt(content, "/notebook/note.org")
	assert.Nil(t, err)

	assert.Equal(t, note.Title.String(), "My Note")
	assert.Equal(t, note.Tags, []string{"tag1", "tag2"})
	assert.True(t, len(note.Links) == 1)
	if len(note.Links) == 1 {
		assert.Equal(t, note.Links[0].Href, "other.org")
	}
	assert.False(t, note.Body.IsNull())
	assert.Equal(t, note.Body.String(), "Some text with a link [[file:other.org][Other note]].")
}
