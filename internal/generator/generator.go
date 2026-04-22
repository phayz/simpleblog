package generator

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/user/myblog/internal/config"
	"github.com/user/myblog/internal/content"
)

type Generator struct {
	cfg      *config.Config
	posts    []content.Post
	templates *template.Template
	funcMap  template.FuncMap
}

type PageData struct {
	Site           *config.Config
	Posts         []content.Post
	Post          *content.Post
	Tags          map[string]int
	RecentPosts   []content.Post
	Content       template.HTML
	SidebarLeft   bool
	SearchEnabled bool
	TagName       string
}

func New(cfg *config.Config) *Generator {
	g := &Generator{
		cfg:     cfg,
		funcMap: template.FuncMap{},
	}

	g.funcMap["formatDate"] = func(d time.Time) string {
		return d.Format("January 2, 2006")
	}
	g.funcMap["formatISO"] = func(d time.Time) string {
		return d.Format(time.RFC3339)
	}
	g.funcMap["json"] = func(v interface{}) string {
		return fmt.Sprintf("%v", v)
	}
	g.funcMap["html"] = func(s string) template.HTML {
		return template.HTML(s)
	}
	g.funcMap["escape"] = func(s string) string {
		return escapeHTML(s)
	}
	g.funcMap["urlize"] = func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, " ", "-"))
	}
	g.funcMap["now"] = func() time.Time {
		return time.Now()
	}
	g.funcMap["hasPost"] = func(p *content.Post) bool {
		if p == nil {
			return false
		}
		return p.Title != ""
	}

	return g
}

func (g *Generator) LoadTemplates() error {
	themePath := "themes/default"

	pattern := themePath + "/*.html"
	files, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		return fmt.Errorf("no templates found in %s", themePath)
	}

	tmpl := template.Must(template.New("layout").Funcs(g.funcMap).Parse(""))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		clone, err := tmpl.Clone()
		if err != nil {
			continue
		}
		clone, err = clone.Parse(string(data))
		if err != nil {
			continue
		}
		tmpl = clone
	}

	g.templates = tmpl
	return nil
}

func (g *Generator) Generate(posts []content.Post) error {
	g.posts = posts

	outputDir := g.cfg.OutputPath()
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	if err := g.copyStatic(); err != nil {
		return err
	}

	data := g.buildPageData()

	emptyPost := content.Post{}
	data.Post = &emptyPost

	if err := g.generateIndex(data); err != nil {
		return err
	}

	for _, post := range posts {
		if post.Draft {
			continue
		}
		if err := g.generatePost(post, data); err != nil {
			continue
		}
	}

	if err := g.generateTagPages(data); err != nil {
		return err
	}

	return nil
}

func (g *Generator) copyStatic() error {
	staticSrc := "static"
	staticDst := filepath.Join(g.cfg.OutputPath(), "static")

	if err := os.MkdirAll(staticDst, 0755); err != nil {
		return err
	}

	if _, err := os.Stat(staticSrc); err == nil {
		if err := copyDir(staticSrc, staticDst); err != nil {
			return err
		}
	}

	return nil
}

func (g *Generator) buildPageData() PageData {
	var published []content.Post
	for _, p := range g.posts {
		if !p.Draft {
			published = append(published, p)
		}
	}

	sorted := make([]content.Post, len(published))
	copy(sorted, published)
	sort.Sort(content.ByDate(sorted))

	var recent []content.Post
	if len(sorted) > 0 {
		count := g.cfg.Sidebar.RecentCount
		if count > len(sorted) {
			count = len(sorted)
		}
		recent = sorted[:count]
	}

	tags := make(map[string]int)
	for _, p := range published {
		for _, tag := range p.Tags {
			tag = strings.ToLower(tag)
			tags[tag]++
		}
	}

	sidebarLeft := g.cfg.Sidebar.Position == "left"

	return PageData{
		Site:           g.cfg,
		Posts:          published,
		Tags:           tags,
		RecentPosts:    recent,
		SidebarLeft:    sidebarLeft,
		SearchEnabled: g.cfg.Features.Search,
	}
}

func (g *Generator) generateIndex(data PageData) error {
	return g.renderTemplate("layout", data, "index.html")
}

func (g *Generator) generatePost(post content.Post, data PageData) error {
	data.Post = &post
	data.Content = template.HTML(post.HTML)

	filename := post.Slug + ".html"

	return g.renderTemplate("post", data, filename)
}

func (g *Generator) generateTagPages(data PageData) error {
	tagsDir := filepath.Join(g.cfg.OutputPath(), "tags")
	if err := os.MkdirAll(tagsDir, 0755); err != nil {
		return err
	}

	for tag := range data.Tags {
		var tagPosts []content.Post
		for _, post := range data.Posts {
			if containsTag(post.Tags, tag) {
				tagPosts = append(tagPosts, post)
			}
		}

		tagData := PageData{
			Site:           data.Site,
			Posts:         tagPosts,
			Tags:          data.Tags,
			RecentPosts:   data.RecentPosts,
			SidebarLeft:   data.SidebarLeft,
			SearchEnabled: data.SearchEnabled,
			TagName:       tag,
		}

		tagFile := tag + ".html"
		if err := g.renderTemplate("tag", tagData, "tags/"+tagFile); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to generate tag page for %s: %v\n", tag, err)
		}
	}

	return nil
}

func containsTag(tags []string, tag string) bool {
	tagLower := strings.ToLower(tag)
	for _, t := range tags {
		if strings.ToLower(t) == tagLower {
			return true
		}
	}
	return false
}

func (g *Generator) renderTemplate(name string, data interface{}, output string) error {
	tmpl := g.templates.Lookup(name)
	if tmpl == nil {
		return fmt.Errorf("template %s not found", name)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}

	outPath := filepath.Join(g.cfg.OutputPath(), output)
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}

	return os.WriteFile(outPath, buf.Bytes(), 0644)
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, _ := filepath.Rel(src, path)
		dstPath := filepath.Join(dst, rel)

		if info.IsDir() {
			return os.MkdirAll(dstPath, 0755)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(dstPath, data, info.Mode())
	})
}

func escapeHTML(s string) string {
	var buf strings.Builder
	for _, c := range s {
		switch c {
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		case '"':
			buf.WriteString("&quot;")
		case '\'':
			buf.WriteString("&#39;")
		case '&':
			buf.WriteString("&amp;")
		default:
			buf.WriteRune(c)
		}
	}
	return buf.String()
}