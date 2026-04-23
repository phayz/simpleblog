package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Site      SiteConfig      `yaml:"site"`
	Build     BuildConfig     `yaml:"build"`
	Sidebar   SidebarConfig   `yaml:"sidebar"`
	Features  FeaturesConfig  `yaml:"features"`
	Themes    ThemesConfig    `yaml:"themes"`
}

type SiteConfig struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	URL         string `yaml:"url"`
	Author      string `yaml:"author"`
	Favicon     string `yaml:"favicon"`
}

type BuildConfig struct {
	ContentDir   string `yaml:"content_dir"`
	OutputDir    string `yaml:"output_dir"`
	PostsPerPage int    `yaml:"posts_per_page"`
}

type SidebarConfig struct {
	Position    string `yaml:"position"`
	ShowTags    bool   `yaml:"show_tags"`
	ShowRecent  bool   `yaml:"show_recent"`
	RecentCount int    `yaml:"recent_count"`
}

type FeaturesConfig struct {
	RSS                bool `yaml:"rss"`
	CodeHighlighting   bool `yaml:"code_highlighting"`
	Search            bool `yaml:"search"`
}

type ThemesConfig struct {
	Templates string `yaml:"templates"`
	Light     string `yaml:"light"`
	Dark      string `yaml:"dark"`
}

func Default() *Config {
	return &Config{
		Site: SiteConfig{
			Title:       "My Blog",
			Description: "A simple blog",
			URL:         "http://localhost:8080",
			Author:     "Anonymous",
		},
		Build: BuildConfig{
			ContentDir: "content/posts",
			OutputDir:  "public",
		},
		Sidebar: SidebarConfig{
			Position:    "right",
			ShowTags:    true,
			ShowRecent: true,
			RecentCount: 5,
		},
		Features: FeaturesConfig{
			RSS:                true,
			CodeHighlighting: true,
			Search:            true,
		},
		Themes: ThemesConfig{
			Templates: "default",
			Light:     "default",
			Dark:      "modern",
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Site.URL == "" {
		c.Site.URL = "http://localhost:8080"
	}
	if c.Build.ContentDir == "" {
		c.Build.ContentDir = "content/posts"
	}
	if c.Build.OutputDir == "" {
		c.Build.OutputDir = "public"
	}
	if c.Build.PostsPerPage <= 0 {
		c.Build.PostsPerPage = 10
	}
	if c.Sidebar.Position != "left" && c.Sidebar.Position != "right" {
		c.Sidebar.Position = "right"
	}
	if c.Sidebar.RecentCount < 1 {
		c.Sidebar.RecentCount = 5
	}
	if c.Themes.Templates == "" {
		c.Themes.Templates = "default"
	}
	if c.Themes.Light == "" {
		c.Themes.Light = c.Themes.Templates
	}
	if c.Themes.Dark == "" {
		c.Themes.Dark = c.Themes.Templates
	}
	return nil
}

func (c *Config) OutputPath() string {
	return c.Build.OutputDir
}