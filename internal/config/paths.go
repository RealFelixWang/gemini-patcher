package config

import (
	"os"
	"path/filepath"
	"runtime"
)

type PlatformPaths struct {
	LocalStatePath string
	BackupDir      string
}

func GetPlatformPaths() PlatformPaths {
	var localStatePath string

	home, _ := os.UserHomeDir()

	switch runtime.GOOS {
	case "darwin":
		localStatePath = filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Local State")
	case "linux":
		localStatePath = filepath.Join(home, ".config", "google-chrome", "Local State")
	case "windows":
		appData := os.Getenv("LOCALAPPDATA")
		if appData == "" {
			appData = filepath.Join(home, "AppData", "Local")
		}
		localStatePath = filepath.Join(appData, "Google", "Chrome", "User Data", "Local State")
	}

	backupDir := filepath.Join(home, ".gemini-patcher", "backups")

	return PlatformPaths{
		LocalStatePath: localStatePath,
		BackupDir:      backupDir,
	}
}
