package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tahxin/keepcli/internal/app"
	"github.com/tahxin/keepcli/internal/storage"
	"github.com/tahxin/keepcli/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.Value)
		return
	}

	dbPath, err := defaultDBPath()
	if err != nil {
		runStartupError(err)
		return
	}
	db, err := storage.Open(dbPath)
	if err != nil {
		runStartupError(fmt.Errorf("open database %s: %w", dbPath, err))
		return
	}
	defer db.Close()

	repo := storage.NewNoteRepository(db)
	p := tea.NewProgram(app.NewWithRepo(repo), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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
