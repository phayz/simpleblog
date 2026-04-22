package search

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/user/myblog/internal/content"
)

type SearchIndex struct {
	Posts []SearchPost `json:"posts"`
}

type SearchPost struct {
	Slug        string   `json:"slug"`
	Title      string   `json:"title"`
	Date       string   `json:"date"`
	Tags       []string `json:"tags"`
	Description string  `json:"description"`
	Content    string   `json:"content"`
}

func BuildIndex(posts []content.Post, outputDir string) error {
	var idx []SearchPost

	for _, p := range posts {
		if p.Draft {
			continue
		}

		idx = append(idx, SearchPost{
			Slug:        p.Slug,
			Title:      p.Title,
			Date:       p.Date.Format("2006-01-02"),
			Tags:       p.Tags,
			Description: p.Description,
			Content:    stripHTML(p.HTML),
		})
	}

	data, err := json.MarshalIndent(SearchIndex{Posts: idx}, "", "  ")
	if err != nil {
		return err
	}

	outPath := filepath.Join(outputDir, "search.json")
	return os.WriteFile(outPath, data, 0644)
}

func stripHTML(s string) string {
	var buf strings.Builder
	inTag := false

	for _, c := range s {
		switch c {
		case '<':
			inTag = true
		case '>':
			inTag = false
		case '\n', '\r':
			buf.WriteByte(' ')
		default:
			if !inTag {
				buf.WriteRune(c)
			}
		}
	}

	return strings.Join(strings.Fields(buf.String()), " ")
}

type Filter struct {
	Query  string
	Posts  []content.Post
	 results []content.Post
}

func NewFilter(posts []content.Post) *Filter {
	var published []content.Post
	for _, p := range posts {
		if !p.Draft {
			published = append(published, p)
		}
	}
	sort.Sort(content.ByDate(published))

	return &Filter{
		Posts: published,
	}
}

func (f *Filter) Search(query string) []content.Post {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return f.Posts
	}

	var results []content.Post
	terms := strings.Fields(query)

	for _, p := range f.Posts {
		text := strings.ToLower(p.Title + " " + p.Description + " " + strings.Join(p.Tags, " "))
		match := true
		for _, term := range terms {
			if !strings.Contains(text, term) {
				match = false
				break
			}
		}
		if match {
			results = append(results, p)
		}
	}

	return results
}