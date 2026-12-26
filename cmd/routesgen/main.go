package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/RevoTale/nginx-routesgen/internal/routesgen"
	"github.com/RevoTale/nginx-routesgen/nginx"
)

func main() {
	var (
		check     = flag.Bool("check", false, "verify generated files are up to date")
		config    = flag.String("config", "routes.yml", "path to routes manifest")
		outputDir = flag.String("output-dir", "out", "build directory for the Nginx configuration tree")
	)

	flag.Parse()

	if err := run(*config, *outputDir, *check); err != nil {
		fmt.Fprintf(os.Stderr, "routesgen: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath string, outputDir string, check bool) error {
	cfg, err := routesgen.LoadConfig(configPath)
	if err != nil {
		return err
	}

	routes, err := routesgen.GenerateOutputs(cfg)
	if err != nil {
		return err
	}

	outputs := make(map[string]string)
	for name, content := range routes {
		outputs[filepath.Join("templates", "routes", name)] = content
	}
	err = fs.WalkDir(nginx.Files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := nginx.Files.ReadFile(path)
		if err != nil {
			return err
		}
		outputs[path] = string(data)
		return nil
	})
	if err != nil {
		return fmt.Errorf("read embedded configuration: %w", err)
	}

	changes, err := syncOutputs(outputDir, outputs, check)
	if err != nil {
		return err
	}

	if check && len(changes) > 0 {
		sort.Strings(changes)
		return fmt.Errorf("generated files are out of date:\n%s", strings.Join(changes, "\n"))
	}

	return nil
}

func syncOutputs(outputDir string, outputs map[string]string, check bool) ([]string, error) {
	var changes []string
	for name, content := range outputs {
		path := filepath.Join(outputDir, name)

		current, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		if err == nil && string(current) == content {
			continue
		}

		changes = append(changes, path)
		if check {
			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create output directory: %w", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", path, err)
		}
	}

	dir := filepath.Join(outputDir, "templates", "routes")
	actualFiles, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("list generated route templates: %w", err)
	}

	for _, file := range actualFiles {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".conf.template") {
			continue
		}
		name := filepath.Join("templates", "routes", file.Name())
		if _, ok := outputs[name]; ok {
			continue
		}

		path := filepath.Join(dir, file.Name())
		changes = append(changes, path)
		if check {
			continue
		}

		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("remove stale file %s: %w", path, err)
		}
	}

	return changes, nil
}
