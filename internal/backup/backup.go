package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/RealFelixWang/gemini-patcher/internal/chrome"
	"github.com/RealFelixWang/gemini-patcher/internal/config"
)

type BackupInfo struct {
	Name      string
	Path      string
	Timestamp time.Time
	Size      int64
}

func CreateBackup(localStatePath, backupDir string) (string, error) {
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	data, err := os.ReadFile(localStatePath)
	if err != nil {
		return "", fmt.Errorf("failed to read Local State: %w", err)
	}

	timestamp := chrome.GetTimestamp()
	backupName := fmt.Sprintf("Local_State_%s", timestamp)
	backupPath := filepath.Join(backupDir, backupName)

	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup: %w", err)
	}

	cleanupOldBackups(backupDir)

	return backupPath, nil
}

func RestoreBackup(backupPath, localStatePath string) error {
	if !fileExists(backupPath) {
		return fmt.Errorf("backup file not found: %s", backupPath)
	}

	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}

	if err := os.WriteFile(localStatePath, data, 0644); err != nil {
		return fmt.Errorf("failed to restore Local State: %w", err)
	}

	return nil
}

func ListBackups(backupDir string) ([]BackupInfo, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []BackupInfo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "Local_State_") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		bakPath := filepath.Join(backupDir, entry.Name())
		ts, _ := parseTimestamp(entry.Name())

		backups = append(backups, BackupInfo{
			Name:      entry.Name(),
			Path:      bakPath,
			Timestamp: ts,
			Size:      info.Size(),
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].Timestamp.After(backups[j].Timestamp)
	})

	return backups, nil
}

func cleanupOldBackups(backupDir string) {
	backups, err := ListBackups(backupDir)
	if err != nil || len(backups) <= config.MaxBackups {
		return
	}

	for _, bak := range backups[config.MaxBackups:] {
		os.Remove(bak.Path)
	}
}

func parseTimestamp(name string) (time.Time, error) {
	name = strings.TrimPrefix(name, "Local_State_")
	return time.Parse("2006-01-02_15-04-05", name)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
