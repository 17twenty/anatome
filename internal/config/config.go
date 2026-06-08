package config

import (
	"flag"
	"fmt"
	"os"
)

// ServeConfig holds configuration for the dynamic serving mode.
type ServeConfig struct {
	Addr    string
	DB      string
	Media   string
	BaseURL string
	Dev     bool
}

// ParseServeFlags parses CLI flags for the `anatome serve` command.
func ParseServeFlags(args []string) (*ServeConfig, error) {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	cfg := &ServeConfig{}

	fs.StringVar(&cfg.Addr, "addr", ":8080", "address to listen on")
	fs.StringVar(&cfg.DB, "db", "./data/anatome.sqlite", "path to SQLite database file")
	fs.StringVar(&cfg.Media, "media", "./data/media", "path to media storage directory")
	fs.StringVar(&cfg.BaseURL, "base-url", "", "base URL of the site, e.g. https://anatome.curiola.com")
	fs.BoolVar(&cfg.Dev, "dev", false, "enable development mode (relaxed CSP, verbose logging)")

	fs.Usage = func() {
		fmt.Println("Usage: anatome serve [flags]")
		fmt.Println()
		fmt.Println("Start the Anatome dynamic web application server.")
		fmt.Println()
		fmt.Println("Flags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil, fmt.Errorf("help requested")
		}
		return nil, err
	}

	return cfg, nil
}

// StaticConfig holds configuration for the static generation mode.
type StaticConfig struct {
	Album       string
	Date        string
	Path        string
	OutputPath  string
	Slug        string
	Description string
	Force       bool
	Clean       bool
	BasePath    string
}

// ParseStaticFlags parses CLI flags for the `anatome static` command.
func ParseStaticFlags(args []string) (*StaticConfig, error) {
	fs := flag.NewFlagSet("static", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	cfg := &StaticConfig{}

	fs.StringVar(&cfg.Album, "album", "", "human-readable album title (required)")
	fs.StringVar(&cfg.Date, "date", "", "album date in YYYY-MM-DD format (required)")
	fs.StringVar(&cfg.Path, "path", "", "source folder containing photos (required)")
	fs.StringVar(&cfg.OutputPath, "output-path", "./dist", "output directory for the generated static site")
	fs.StringVar(&cfg.Slug, "slug", "", "override the album slug (derived from --album if omitted)")
	fs.StringVar(&cfg.Description, "description", "", "album description")
	fs.BoolVar(&cfg.Force, "force", false, "overwrite existing album with the same slug")
	fs.BoolVar(&cfg.Clean, "clean", false, "remove orphaned generated files for this album before regenerating")
	fs.StringVar(&cfg.BasePath, "base-path", "/", "URL path prefix for sub-directory deployments")

	fs.Usage = func() {
		fmt.Println("Usage: anatome static [flags]")
		fmt.Println()
		fmt.Println("Generate a static photo album site from a folder of images.")
		fmt.Println("Does not start a web server and does not require SQLite.")
		fmt.Println()
		fmt.Println("Flags:")
		fs.PrintDefaults()
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println(`  anatome static --album="Meyer Family Weekend" --date="2026-01-01" \`)
		fmt.Println(`                 --path=/path/to/photos --output-path=./dist`)
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil, fmt.Errorf("help requested")
		}
		return nil, err
	}

	// Validate required flags.
	if cfg.Album == "" {
		return nil, fmt.Errorf("--album is required")
	}
	if cfg.Date == "" {
		return nil, fmt.Errorf("--date is required")
	}
	if cfg.Path == "" {
		return nil, fmt.Errorf("--path is required")
	}

	return cfg, nil
}
