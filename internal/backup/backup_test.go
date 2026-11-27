package backup

import (
    "os"
    "path/filepath"
    "testing"
)

func TestCreateBackup(t *testing.T) {
    // Setup: create a temporary config directory and dummy DB file.
    cfgDir, err := os.UserConfigDir()
    if err != nil {
        t.Fatalf("cannot get user config dir: %v", err)
    }
    dbDir := filepath.Join(cfgDir, "keepcli")
    if err := os.MkdirAll(dbDir, 0755); err != nil {
        t.Fatalf("create db dir: %v", err)
    }
    srcPath := filepath.Join(dbDir, "keepcli.db")
    // Write known content.
    data := []byte("test-db-content")
    if err := os.WriteFile(srcPath, data, 0644); err != nil {
        t.Fatalf("write src db: %v", err)
    }
    defer os.Remove(srcPath)

    // Destination temp file.
    dstFile, err := os.CreateTemp("", "keepcli-backup-*.db")
    if err != nil {
        t.Fatalf("create temp dest: %v", err)
    }
    dstPath := dstFile.Name()
    dstFile.Close()
    defer os.Remove(dstPath)

    if err := Create(dstPath); err != nil {
        t.Fatalf("Create backup failed: %v", err)
    }

    // Verify contents match.
    dstData, err := os.ReadFile(dstPath)
    if err != nil {
        t.Fatalf("read dst file: %v", err)
    }
    if !equal(data, dstData) {
        t.Fatalf("backup contents differ: got %q, want %q", string(dstData), string(data))
    }
}

func equal(a, b []byte) bool {
    if len(a) != len(b) {
        return false
    }
    return string(a) == string(b)
}
