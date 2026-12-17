package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lumenlanai/kite/pluginsdk/manifest"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: checkicon PACKAGE.zip [PACKAGE.zip ...]")
		os.Exit(2)
	}
	for _, name := range os.Args[1:] {
		if err := checkPackage(name); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(1)
		}
	}
}

func checkPackage(name string) error {
	pkg, err := zip.OpenReader(name)
	if err != nil {
		return err
	}
	defer pkg.Close()

	seen := make(map[string]bool)
	for _, file := range pkg.File {
		switch file.Name {
		case "assets/icon.png", "assets/icon.svg":
			if seen[file.Name] || !file.Mode().IsRegular() || file.UncompressedSize64 > manifest.MaxIconBytes {
				return fmt.Errorf("invalid or duplicate %s", file.Name)
			}
			stream, err := file.Open()
			if err != nil {
				return fmt.Errorf("%s: %w", file.Name, err)
			}
			body, err := io.ReadAll(io.LimitReader(stream, manifest.MaxIconBytes+1))
			stream.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", file.Name, err)
			}
			// Check each icon independently so a valid PNG cannot mask an invalid SVG.
			if _, ok := manifest.SelectIcon(map[string][]byte{file.Name: body}); !ok {
				return fmt.Errorf("invalid %s", file.Name)
			}
			seen[file.Name] = true
		case "assets/":
			if !file.FileInfo().IsDir() {
				return fmt.Errorf("assets/ must be a directory")
			}
		default:
			if file.Name == "assets" || strings.HasPrefix(file.Name, "assets/") {
				return fmt.Errorf("unexpected asset %q", file.Name)
			}
		}
	}
	if seen["assets/icon.svg"] && !seen["assets/icon.png"] {
		return fmt.Errorf("assets/icon.png is required when the package has an icon")
	}
	return nil
}
