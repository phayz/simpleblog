package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"github.com/user/myblog/internal/config"
	"github.com/user/myblog/internal/content"
	"github.com/user/myblog/internal/feed"
	"github.com/user/myblog/internal/generator"
	"github.com/user/myblog/internal/search"
)

var (
	configPath string
	buildOnly  bool
	serveFlag  bool
	port       int
)

func init() {
	flag.StringVar(&configPath, "config", "config.yaml", "Path to config file")
	flag.BoolVar(&buildOnly, "build", true, "Build the site (default: true)")
	flag.BoolVar(&serveFlag, "serve", false, "Build and serve the site")
	flag.IntVar(&port, "port", 8080, "Port to serve on")
	flag.Parse()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	if buildOnly || serveFlag {
		log.Println("Loading posts...")
		parser := content.NewParser()
		posts, err := parser.ParseDir(cfg.Build.ContentDir)
		if err != nil {
			return fmt.Errorf("failed to parse posts: %w", err)
		}

		log.Printf("Found %d posts", len(posts))

		log.Println("Loading templates...")
		gen := generator.New(cfg)
		if err := gen.LoadTemplates(); err != nil {
			return fmt.Errorf("failed to load templates: %w", err)
		}

		log.Println("Generating site...")
		if err := gen.Generate(posts); err != nil {
			return fmt.Errorf("failed to generate site: %w", err)
		}

		if cfg.Features.Search {
			log.Println("Building search index...")
			if err := search.BuildIndex(posts, cfg.Build.OutputDir); err != nil {
				log.Printf("Warning: failed to build search index: %v", err)
			}
		}

		if cfg.Features.RSS {
			log.Println("Generating RSS/Atom feeds...")
			if err := feed.Generate(posts, cfg, cfg.Build.OutputDir); err != nil {
				log.Printf("Warning: failed to generate feeds: %v", err)
			}
		}

		log.Printf("Site generated in %s", cfg.Build.OutputDir)
	}

	if serveFlag {
		return serve(cfg.Build.OutputDir, port)
	}

	return nil
}

func serve(dir string, port int) error {
	log.Printf("Serving at http://localhost:%d", port)

	fs := http.Dir(dir)
	handler := http.FileServer(fs)

	return http.ListenAndServe(fmt.Sprintf(":%d", port), handler)
}