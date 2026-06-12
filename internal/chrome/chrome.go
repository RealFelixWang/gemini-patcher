package chrome

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/RealFelixWang/gemini-patcher/internal/config"
)

type ChromeState struct {
	IsRunning      bool
	GeminiEnabled  bool
	ConfigExists   bool
	LocalStatePath string
}

func DetectChromeState(localStatePath string) ChromeState {
	state := ChromeState{
		LocalStatePath: localStatePath,
		ConfigExists:   fileExists(localStatePath),
		IsRunning:      isChromeRunning(),
	}

	if state.ConfigExists {
		state.GeminiEnabled = checkGeminiEnabled(localStatePath)
	}

	return state
}

func isChromeRunning() bool {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pgrep", "-x", "Google Chrome")
	case "linux":
		cmd = exec.Command("pgrep", "-x", "chrome")
	case "windows":
		cmd = exec.Command("tasklist", "/FI", "IMAGENAME eq chrome.exe")
	}

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(output) > 0
}

func checkGeminiEnabled(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}

	var state map[string]interface{}
	if err := json.Unmarshal(data, &state); err != nil {
		return false
	}

	eligible, ok := state[config.KeyGlicEligible].(bool)
	if !ok || !eligible {
		return false
	}

	country, ok := state[config.KeyVariationsCountry].(string)
	if !ok || country != config.Country {
		return false
	}

	return true
}

func EnableGemini(localStatePath string) error {
	data, err := os.ReadFile(localStatePath)
	if err != nil {
		return fmt.Errorf("failed to read Local State: %w", err)
	}

	var state map[string]interface{}
	if err := json.Unmarshal(data, &state); err != nil {
		return fmt.Errorf("failed to parse Local State JSON: %w", err)
	}

	state[config.KeyGlicEligible] = true
	state[config.KeyVariationsCountry] = config.Country
	state[config.KeyVariationsPermanentCountry] = config.Country

	newData, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(localStatePath, newData, 0644); err != nil {
		return fmt.Errorf("failed to write Local State: %w", err)
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func GetTimestamp() string {
	return time.Now().Format("2006-01-02_15-04-05")
}
