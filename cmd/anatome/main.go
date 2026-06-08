package main

import (
	"fmt"
	"os"

	"github.com/17twenty/anatome/internal/config"
	"github.com/17twenty/anatome/internal/httpserver"
	"github.com/17twenty/anatome/internal/staticgen"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "serve":
		cfg, err := config.ParseServeFlags(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "anatome serve: %v\n", err)
			os.Exit(1)
		}
		if err := httpserver.Run(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "anatome serve: %v\n", err)
			os.Exit(1)
		}
	case "static":
		cfg, err := config.ParseStaticFlags(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "anatome static: %v\n", err)
			os.Exit(1)
		}
		if err := staticgen.Run(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "anatome static: %v\n", err)
			os.Exit(1)
		}
	case "--help", "-h", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Anatome — self-hosted photo sharing

Usage:
  anatome serve   [flags]   Start the dynamic web application server
  anatome static  [flags]   Generate a static album site from a folder of photos

Run 'anatome serve --help' or 'anatome static --help' for flag details.`)
}
