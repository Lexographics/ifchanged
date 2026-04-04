package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	configFlag := flag.String("config", "", "path to a specific *.ifchanged.yaml file")
	stateFlag := flag.String("state", "", "path to state file (default: ~/.ifchanged.yaml)")
	envFileFlag := flag.String("env-file", "", "path to a .env file to load for all commands")
	dryRun := flag.Bool("dry-run", false, "print commands that would run without executing or updating state")
	clean := flag.Bool("clean", false, "remove stored hashes for matched files before running")
	flag.Parse()

	subcommand := ""
	dir := "."
	if flag.NArg() > 0 {
		if flag.Arg(0) == "clean" {
			subcommand = "clean"
			if flag.NArg() > 1 {
				dir = flag.Arg(1)
			}
		} else {
			dir = flag.Arg(0)
		}
	}

	var err error
	dir, err = filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving directory: %v\n", err)
		os.Exit(1)
	}

	var configs []string
	switch {
	case *configFlag != "":
		configs = []string{*configFlag}
	default:
		configs, err = findConfigs(dir)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding configs: %v\n", err)
		os.Exit(1)
	}
	if len(configs) == 0 {
		fmt.Fprintln(os.Stderr, "no *.ifchanged.yaml files found")
		os.Exit(0)
	}

	cfgMap := make(map[string]Config, len(configs))
	for _, cfgPath := range configs {
		cfg, err := loadConfig(cfgPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error loading config %s: %v\n", cfgPath, err)
			continue
		}
		cfgMap[cfgPath] = cfg
	}

	// Resolve the default state path: --state flag takes precedence, then ~/.ifchanged.yaml.
	defaultStatePath := *stateFlag
	if defaultStatePath == "" {
		defaultStatePath, err = defaultStateFilePath()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error resolving state file: %v\n", err)
			os.Exit(1)
		}
	}

	// Group configs by their resolved state path so each state file is
	// loaded and saved exactly once. When --state is given it overrides
	// every config; otherwise each config uses its own cfg.State (or the
	// default if unset).
	stateConfigs := make(map[string][]string)
	for _, cfgPath := range configs {
		cfg, ok := cfgMap[cfgPath]
		if !ok {
			continue
		}
		statePath := defaultStatePath
		if *stateFlag == "" && cfg.State != "" {
			statePath = cfg.State
		}
		stateConfigs[statePath] = append(stateConfigs[statePath], cfgPath)
	}

	if subcommand == "clean" {
		// Clear stored hashes for matched files and exit without running any commands.
		for statePath, cfgPaths := range stateConfigs {
			state, err := loadState(statePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error loading state %s: %v\n", statePath, err)
				continue
			}
			for _, cfgPath := range cfgPaths {
				if err := cleanConfig(cfgMap[cfgPath], cfgPath, dir, state); err != nil {
					fmt.Fprintf(os.Stderr, "error cleaning config %s: %v\n", cfgPath, err)
				}
			}
			if err := saveState(state, statePath); err != nil {
				fmt.Fprintf(os.Stderr, "error saving state %s: %v\n", statePath, err)
			}
		}
		return
	}

	for statePath, cfgPaths := range stateConfigs {
		state, err := loadState(statePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error loading state %s: %v\n", statePath, err)
			continue
		}

		for _, cfgPath := range cfgPaths {
			cfg := cfgMap[cfgPath]

			if *clean {
				if err := cleanConfig(cfg, cfgPath, dir, state); err != nil {
					fmt.Fprintf(os.Stderr, "error cleaning config %s: %v\n", cfgPath, err)
				}
			}

			if err := runConfig(cfg, cfgPath, dir, state, *dryRun, *envFileFlag); err != nil {
				fmt.Fprintf(os.Stderr, "error processing config %s: %v\n", cfgPath, err)
			}
		}

		if *dryRun {
			continue
		}

		if err := saveState(state, statePath); err != nil {
			fmt.Fprintf(os.Stderr, "error saving state %s: %v\n", statePath, err)
		}
	}
}
