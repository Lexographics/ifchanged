package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

)

func stateKey(cfgPath, filePath string) string {
	return cfgPath + ":" + filePath
}

func parseEnvFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	result := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		result[strings.TrimSpace(k)] = v
	}
	return result, nil
}

func loadEnv(envFile string) ([]string, error) {
	if envFile == "" {
		return nil, nil
	}
	envMap, err := parseEnvFile(envFile)
	if err != nil {
		return nil, err
	}
	base := os.Environ()
	merged := make([]string, 0, len(base)+len(envMap))
	for _, e := range base {
		key := strings.SplitN(e, "=", 2)[0]
		if _, ok := envMap[key]; !ok {
			merged = append(merged, e)
		}
	}
	for k, v := range envMap {
		merged = append(merged, k+"="+v)
	}
	return merged, nil
}

func runConfig(cfg Config, cfgPath, dir string, state State, dryRun bool, cliEnvFile string) error {
	envFile := cliEnvFile
	if envFile == "" && cfg.EnvFile != "" {
		envFile = filepath.Join(filepath.Dir(cfgPath), cfg.EnvFile)
	}
	env, err := loadEnv(envFile)
	if err != nil {
		return fmt.Errorf("loading env file %s: %w", envFile, err)
	}
	files, err := matchedFiles(cfg, dir)
	if err != nil {
		return err
	}

	anyChanged := false
	for _, file := range files {
		key := stateKey(cfgPath, file)
		hash, err := hashFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error hashing %s: %v\n", file, err)
			continue
		}

		if state[key] == hash {
			continue
		}

		anyChanged = true

		if dryRun {
			for _, cmdStr := range cfg.Command {
				fmt.Println(expandCmd(cmdStr, file, dir))
			}
			continue
		}

		success := true
		for _, cmdStr := range cfg.Command {
			if err := runCommand(cmdStr, file, dir, env); err != nil {
				fmt.Fprintf(os.Stderr, "command failed for %s: %v\n", file, err)
				success = false
				break
			}
		}

		if success {
			state[key] = hash
		}
	}

	hookCmds := cfg.NoChanges
	if anyChanged {
		hookCmds = cfg.HasChanges
	}

	if dryRun {
		for _, cmdStr := range hookCmds {
			fmt.Println(expandGlobalCmd(cmdStr, dir))
		}
		return nil
	}

	for _, cmdStr := range hookCmds {
		if err := runGlobalCommand(cmdStr, dir, env); err != nil {
			fmt.Fprintf(os.Stderr, "command failed: %v\n", err)
		}
	}

	return nil
}

func cleanConfig(cfg Config, cfgPath, dir string, state State) error {
	files, err := matchedFiles(cfg, dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		delete(state, stateKey(cfgPath, file))
	}
	return nil
}

func expandGlobalCmd(cmdStr, rootDir string) string {
	return strings.NewReplacer(
		"{{workingDirectory}}", rootDir,
	).Replace(cmdStr)
}

func runShell(cmdStr string, env []string) error {
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if env != nil {
		cmd.Env = env
	}
	return cmd.Run()
}

func runGlobalCommand(cmdStr, rootDir string, env []string) error {
	return runShell(expandGlobalCmd(cmdStr, rootDir), env)
}

func expandCmd(cmdStr, filePath, rootDir string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	dir := filepath.Dir(filePath)

	relFile, err := filepath.Rel(rootDir, filePath)
	if err != nil {
		relFile = filePath
	}
	relFile = filepath.ToSlash(relFile)
	relDir := filepath.ToSlash(filepath.Dir(relFile))

	replacer := strings.NewReplacer(
		"{{file}}", filePath, // full path to matched file
		"{{fileName}}", base, // e.g. main.c
		"{{fileStem}}", stem, // e.g. main
		"{{fileExt}}", ext, // e.g. .c
		"{{fileDir}}", dir, // directory containing the file
		"{{relFile}}", relFile, // path relative to run dir
		"{{relFileDir}}", relDir, // directory of relFile
	)
	return replacer.Replace(cmdStr)
}

func runCommand(cmdStr string, filePath, rootDir string, env []string) error {
	return runShell(expandCmd(cmdStr, filePath, rootDir), env)
}
