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

func runConfig(cfg Config, cfgPath, dir string, state State, dryRun bool) error {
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
			if err := runCommand(cmdStr, file, dir); err != nil {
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
		if err := runGlobalCommand(cmdStr, dir); err != nil {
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

func runShell(cmdStr string) error {
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runGlobalCommand(cmdStr, rootDir string) error {
	return runShell(expandGlobalCmd(cmdStr, rootDir))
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

func runCommand(cmdStr string, filePath, rootDir string) error {
	return runShell(expandCmd(cmdStr, filePath, rootDir))
}
