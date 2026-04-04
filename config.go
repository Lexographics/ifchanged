package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Include    []string `yaml:"include"`
	Exclude    []string `yaml:"exclude"`
	Command    []string `yaml:"command"`
	HasChanges []string `yaml:"has-changes"`
	NoChanges  []string `yaml:"no-changes"`
	State      string   `yaml:"state"`
	EnvFile    string   `yaml:"env-file"`
}

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	return cfg, yaml.Unmarshal(data, &cfg)
}

func findConfigs(dir string) ([]string, error) {
	return filepath.Glob(filepath.Join(dir, "*.ifchanged.yaml"))
}

func matchedFiles(cfg Config, dir string) ([]string, error) {
	if len(cfg.Include) == 0 {
		return nil, nil
	}

	included := map[string]string{}

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		for _, pattern := range cfg.Include {
			if matchGlob(pattern, rel) {
				included[path] = rel
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for path, rel := range included {
		for _, pattern := range cfg.Exclude {
			if matchGlob(pattern, rel) {
				delete(included, path)
				break
			}
		}
	}

	result := make([]string, 0, len(included))
	for path := range included {
		result = append(result, path)
	}
	sort.Strings(result)
	return result, nil
}

func matchGlob(pattern, path string) bool {
	return matchParts(strings.Split(pattern, "/"), strings.Split(path, "/"))
}

func matchParts(pattern, path []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			pattern = pattern[1:]
			if len(pattern) == 0 {
				return true
			}
			for i := 0; i <= len(path); i++ {
				if matchParts(pattern, path[i:]) {
					return true
				}
			}
			return false
		}
		if len(path) == 0 {
			return false
		}
		ok, err := filepath.Match(pattern[0], path[0])
		if err != nil || !ok {
			return false
		}
		pattern = pattern[1:]
		path = path[1:]
	}
	return len(path) == 0
}
