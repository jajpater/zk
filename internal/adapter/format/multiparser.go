package format

import (
	"path/filepath"
	"strings"

	"github.com/zk-org/zk/internal/core"
)

// MultiParser routes note parsing based on the file extension.
type MultiParser struct {
	defaultParser core.NoteContentParser
	parsers       map[string]core.NoteContentParser
}

// NewMultiParser creates a new MultiParser.
// The parsers map should use file extensions with or without leading dots.
func NewMultiParser(defaultParser core.NoteContentParser, parsers map[string]core.NoteContentParser) *MultiParser {
	normalized := map[string]core.NoteContentParser{}
	for ext, parser := range parsers {
		normalized[normalizeExt(ext)] = parser
	}
	return &MultiParser{
		defaultParser: defaultParser,
		parsers:       normalized,
	}
}

// ParseNoteContent implements core.NoteContentParser.
func (p *MultiParser) ParseNoteContent(content string) (*core.NoteContent, error) {
	return p.defaultParser.ParseNoteContent(content)
}

// ParseNoteContentAt implements core.NoteContentParserWithPath.
func (p *MultiParser) ParseNoteContentAt(content string, path string) (*core.NoteContent, error) {
	if path != "" {
		ext := normalizeExt(filepath.Ext(path))
		if parser, ok := p.parsers[ext]; ok {
			return core.ParseNoteContentWithPath(parser, content, path)
		}
	}
	return core.ParseNoteContentWithPath(p.defaultParser, content, path)
}

func normalizeExt(ext string) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		return ""
	}
	ext = strings.ToLower(ext)
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}
