package backup

import (
    "fmt"
    "io"
    "os"
    "path/filepath"
)

// Create copies the KeepCLI SQLite database to the provided destination path.
// It determines the default database location using the same logic as the main
// application (os.UserConfigDir + "keepcli/keepcli.db"). The function ensures
// the source file exists, opens it read‑only, and copies its contents to the
// destination. Any error encountered during the process is returned.
func Create(dstPath string) error {
    // Determine source DB path.
    cfgDir, err := os.UserConfigDir()
    if err != nil {
        return fmt.Errorf("cannot determine user config directory: %w", err)
    }
    srcPath := filepath.Join(cfgDir, "keepcli", "keepcli.db")

    // Open source file for reading.
    srcFile, err := os.Open(srcPath)
    if err != nil {
        return fmt.Errorf("open source db %s: %w", srcPath, err)
    }
    defer srcFile.Close()

    // Ensure destination directory exists.
    if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
        return fmt.Errorf("create destination directory: %w", err)
    }

    // Create destination file.
    dstFile, err := os.Create(dstPath)
    if err != nil {
        return fmt.Errorf("create destination file %s: %w", dstPath, err)
    }
    defer func() {
        // Close and sync to ensure data is flushed.
        dstFile.Sync()
        dstFile.Close()
    }()

    // Copy contents.
    if _, err := io.Copy(dstFile, srcFile); err != nil {
        return fmt.Errorf("copy data: %w", err)
    }
    return nil
}
