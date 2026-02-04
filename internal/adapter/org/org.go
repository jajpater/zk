package org

import (
	"bufio"
	"reflect"
	"strings"

	orgparser "github.com/niklasfasching/go-org/org"
	"github.com/zk-org/zk/internal/core"
	"github.com/zk-org/zk/internal/util"
	"github.com/zk-org/zk/internal/util/opt"
	strutil "github.com/zk-org/zk/internal/util/strings"
)

// Parser parses the content of Org notes.
type Parser struct {
	logger util.Logger
}

// NewParser creates a new Org parser.
func NewParser(logger util.Logger) *Parser {
	return &Parser{logger: logger}
}

// ParseNoteContent implements core.NoteContentParser.
func (p *Parser) ParseNoteContent(content string) (*core.NoteContent, error) {
	return p.ParseNoteContentAt(content, "./")
}

// ParseNoteContentAt implements core.NoteContentParserWithPath.
func (p *Parser) ParseNoteContentAt(content string, path string) (*core.NoteContent, error) {
	if path == "" {
		path = "./"
	}

	doc := orgparser.New().Parse(strings.NewReader(content), path)
	if doc.Error != nil {
		return nil, doc.Error
	}

	title, titleSource := parseTitle(doc)
	body := stripTitle(content, titleSource)
	body = stripFirstMatchingLine(body, func(line string) bool {
		line = strings.TrimSpace(line)
		return strings.HasPrefix(strings.ToUpper(line), "#+FILETAGS:")
	})
	body = strings.TrimSpace(body)

	tags := parseFileTags(doc)

	links := parseLinks(doc)

	return &core.NoteContent{
		Title:    title,
		Body:     opt.NewNotEmptyString(body),
		Lead:     parseLead(body),
		Links:    links,
		Tags:     tags,
		Metadata: map[string]any{},
	}, nil
}

type titleSource int

const (
	titleSourceNone titleSource = iota
	titleSourceKeyword
	titleSourceHeadline
)

func parseTitle(doc *orgparser.Document) (title opt.String, source titleSource) {
	if doc == nil {
		return opt.NullString, titleSourceNone
	}

	if t := strings.TrimSpace(bufferSetting(doc, "TITLE")); t != "" {
		return opt.NewNotEmptyString(t), titleSourceKeyword
	}

	if headline := firstHeadlineTitle(doc); headline != "" {
		return opt.NewNotEmptyString(headline), titleSourceHeadline
	}

	return opt.NullString, titleSourceNone
}

func bufferSetting(doc *orgparser.Document, key string) string {
	if doc == nil {
		return ""
	}
	if doc.BufferSettings == nil {
		return ""
	}
	return doc.BufferSettings[strings.ToUpper(key)]
}

func firstHeadlineTitle(doc *orgparser.Document) string {
	if doc == nil {
		return ""
	}
	for _, section := range doc.Outline.Children {
		if section != nil && section.Headline != nil {
			return strings.TrimSpace(orgparser.String(section.Headline.Title...))
		}
	}
	return ""
}

func parseFileTags(doc *orgparser.Document) []string {
	raw := strings.TrimSpace(bufferSetting(doc, "FILETAGS"))
	if raw == "" {
		return []string{}
	}
	parts := strings.Split(raw, ":")
	tags := []string{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tags = append(tags, part)
	}
	return strutil.RemoveDuplicates(tags)
}

func parseLinks(doc *orgparser.Document) []core.Link {
	if doc == nil {
		return []core.Link{}
	}
	links := []core.Link{}

	walkNodes(doc.Nodes, func(n orgparser.Node) {
		if link, ok := n.(orgparser.RegularLink); ok {
			if link.Protocol != "file" {
				return
			}
			href := strings.TrimSpace(link.URL)
			if strings.HasPrefix(href, "file:") {
				href = strings.TrimPrefix(href, "file:")
			}
			if href == "" {
				return
			}
			title := ""
			if len(link.Description) > 0 {
				title = strings.TrimSpace(orgparser.String(link.Description...))
			}
			links = append(links, core.Link{
				Title:      title,
				Href:       href,
				Type:       core.LinkTypeMarkdown,
				IsExternal: false,
				Rels:       []core.LinkRelation{},
			})
			return
		}
	})

	return links
}

func walkNodes(nodes []orgparser.Node, visit func(orgparser.Node)) {
	for _, n := range nodes {
		walkNode(n, visit)
	}
}

func walkNode(n orgparser.Node, visit func(orgparser.Node)) {
	if n == nil {
		return
	}
	visit(n)

	v := reflect.ValueOf(n)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if !field.IsValid() {
			continue
		}
		if field.Kind() == reflect.Pointer && field.IsNil() {
			continue
		}
		if field.CanInterface() {
			if node, ok := field.Interface().(orgparser.Node); ok {
				walkNode(node, visit)
				continue
			}
		}
		if field.Kind() == reflect.Slice {
			for j := 0; j < field.Len(); j++ {
				elem := field.Index(j)
				if !elem.IsValid() {
					continue
				}
				if elem.CanInterface() {
					if node, ok := elem.Interface().(orgparser.Node); ok {
						walkNode(node, visit)
					}
				}
			}
		}
	}
}

func stripTitle(content string, source titleSource) string {
	switch source {
	case titleSourceKeyword:
		return stripFirstMatchingLine(content, func(line string) bool {
			line = strings.TrimSpace(line)
			return strings.HasPrefix(strings.ToUpper(line), "#+TITLE:")
		})
	case titleSourceHeadline:
		return stripFirstMatchingLine(content, func(line string) bool {
			line = strings.TrimSpace(line)
			return strings.HasPrefix(line, "*")
		})
	default:
		return content
	}
}

func stripFirstMatchingLine(content string, match func(line string) bool) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	lines := []string{}
	removed := false
	for scanner.Scan() {
		line := scanner.Text()
		if !removed && match(line) {
			removed = true
			continue
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func parseLead(body string) opt.String {
	var lead strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(body))
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			break
		}
		lead.WriteString(scanner.Text() + "\n")
	}
	return opt.NewNotEmptyString(strings.TrimSpace(lead.String()))
}
