package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/app"
	"github.com/tahxin/keepcli/internal/backup"
	"github.com/tahxin/keepcli/internal/config"
	"github.com/tahxin/keepcli/internal/export"
	importjson "github.com/tahxin/keepcli/internal/import"
	"github.com/tahxin/keepcli/internal/search"
	"github.com/tahxin/keepcli/internal/storage"
	"github.com/tahxin/keepcli/internal/version"
)

func main() {
	// ----- flag definitions -------------------------------------------------
	configPath := flag.String("config", "", "custom path to keepcli.db (overrides default config directory)")
	showVersion := flag.Bool("version", false, "print version")
	showDataDir := flag.Bool("data-dir", false, "print data directory path")
	backupPath := flag.String("backup", "", "create backup of DB at given path")
	demo := flag.Bool("demo", false, "run KeepCLI with temporary fake data for a quick demo")
	flag.Parse()

	// ----- version ---------------------------------------------------------
	if *showVersion {
		fmt.Println(version.Value)
		return
	}

	// ----- data-dir --------------------------------------------------------
	if *showDataDir {
		fmt.Println(filepath.Dir(resolveDBPath(*configPath)))
		return
	}

	// ----- demo ------------------------------------------------------------
	if *demo {
		if err := app.RunDemo(); err != nil {
			fmt.Fprintf(os.Stderr, "demo failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// ----- backup ----------------------------------------------------------
	if *backupPath != "" {
		if err := backup.Create(*backupPath); err != nil {
			fmt.Fprintf(os.Stderr, "backup failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Backup created at %s\n", *backupPath)
		return
	}

	// ----- sub-command handling (export / import / search) ------------------
	if flag.NArg() > 0 {
		cmd := flag.Arg(0)
		switch cmd {
		case "export":
			// usage: keepcli export <json|csv> <dest>
			if flag.NArg() < 3 {
				fmt.Fprintln(os.Stderr, "usage: keepcli export <json|csv> <dest>")
				os.Exit(1)
			}
			format := flag.Arg(1)
			dest := flag.Arg(2)

			dbPath := resolveDBPath(*configPath)
			db, err := storage.Open(dbPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open db error: %v\n", err)
				os.Exit(1)
			}
			defer db.Close()
			repo := storage.NewNoteRepository(db)

			switch format {
			case "json":
				if err := export.ExportAll(repo, dest); err != nil {
					fmt.Fprintf(os.Stderr, "export error: %v\n", err)
					os.Exit(1)
				}
			case "csv":
				if err := export.ExportAllCSV(repo, dest); err != nil {
					fmt.Fprintf(os.Stderr, "export error: %v\n", err)
					os.Exit(1)
				}
			case "markdown", "md":
				if err := export.ExportAllMarkdown(repo, dest); err != nil {
					fmt.Fprintf(os.Stderr, "export error: %v\n", err)
					os.Exit(1)
				}
			default:
				fmt.Fprintln(os.Stderr, "unknown export format:", format)
				os.Exit(1)
			}
			fmt.Println("Export completed")
			return

		case "import":
			// usage: keepcli import <json|csv> <src> [--replace]
			if flag.NArg() < 3 {
				fmt.Fprintln(os.Stderr, "usage: keepcli import <json|csv> <src> [--replace]")
				os.Exit(1)
			}
			format := flag.Arg(1)
			src := flag.Arg(2)
			replace := flag.NArg() > 3 && flag.Arg(3) == "--replace"

			dbPath := resolveDBPath(*configPath)
			db, err := storage.Open(dbPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open db error: %v\n", err)
				os.Exit(1)
			}
			defer db.Close()
			repo := storage.NewNoteRepository(db)

			switch format {
			case "json":
				if err := importjson.ImportAll(src, repo, replace); err != nil {
					fmt.Fprintf(os.Stderr, "import error: %v\n", err)
					os.Exit(1)
				}
			case "csv":
				if err := importjson.ImportAllCSV(repo, src, replace); err != nil {
					fmt.Fprintf(os.Stderr, "import error: %v\n", err)
					os.Exit(1)
				}
			case "markdown", "md":
				if err := importjson.ImportAllMarkdown(repo, src, replace); err != nil {
					fmt.Fprintf(os.Stderr, "import error: %v\n", err)
					os.Exit(1)
				}
			default:
				fmt.Fprintln(os.Stderr, "unknown import format:", format)
				os.Exit(1)
			}
			fmt.Println("Import completed")
			return

		case "search":
			// usage: keepcli search <pattern>
			if flag.NArg() < 2 {
				fmt.Fprintln(os.Stderr, "usage: keepcli search <pattern>")
				os.Exit(1)
			}
			pattern := flag.Arg(1)
			dbPath := resolveDBPath(*configPath)
			db, err := storage.Open(dbPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open db error: %v\n", err)
				os.Exit(1)
			}
			defer db.Close()
			repo := storage.NewNoteRepository(db)
			notes, err := repo.List(context.Background())
			if err != nil {
				fmt.Fprintf(os.Stderr, "list notes error: %v\n", err)
				os.Exit(1)
			}
			matches := search.FuzzyMatchNotes(notes, pattern)
			for _, n := range matches {
				fmt.Printf("%s\n", n.Title)
			}
			return

		default:
			fmt.Fprintln(os.Stderr, "unknown command:", cmd)
			os.Exit(1)
		}
	}

	// ----- normal startup --------------------------------------------------
	dbPath := resolveDBPath(*configPath)
	db, err := storage.Open(dbPath)
	if err != nil {
		runStartupError(fmt.Errorf("open database %s: %w", dbPath, err))
		return
	}
	defer db.Close()

	repo := storage.NewNoteRepository(db)
	labelRepo := storage.NewLabelRepository(db)
	m := app.NewWithRepos(repo, labelRepo)
	if cfgPath, err := config.DefaultPath(); err == nil {
		if cfg, err := config.Load(cfgPath); err == nil {
			m.ApplyConfig(cfg, cfgPath)
		}
	}
	p := tea.NewProgram(m, tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// resolveDBPath returns the custom config path if set, otherwise the default.
func resolveDBPath(custom string) string {
	if custom != "" {
		return custom
	}
	p, err := defaultDBPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config dir error: %v\n", err)
		os.Exit(1)
	}
	return p
}

func runStartupError(err error) {
	p := tea.NewProgram(app.NewWithStartupError(err), tea.WithMouseCellMotion())
	if _, runErr := p.Run(); runErr != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, runErr)
		os.Exit(1)
	}
}

func defaultDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config dir: %w", err)
	}
	return filepath.Join(dir, "keepcli", "keepcli.db"), nil
}
