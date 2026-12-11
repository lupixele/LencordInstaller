/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2026 Vendicated and Vencord contributors
 */

package main

import (
	"errors"
	"os"
	path "path/filepath"
	"strings"
)

const launcherSettingsFileName = "launcher_settings.toml"

const (
	launcherDistApp     = "app"
	launcherDistPhoenix = "phoenix"
)

func parseLauncherDistribution(content string) string {
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, '#'); idx != -1 {
			line = strings.TrimSpace(line[:idx])
		}
		eqIdx := strings.IndexByte(line, '=')
		if eqIdx == -1 {
			continue
		}
		key := strings.TrimSpace(line[:eqIdx])
		if key != "distribution" {
			continue
		}
		val := strings.TrimSpace(line[eqIdx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		return strings.ToLower(strings.TrimSpace(val))
	}
	return ""
}

func readLauncherDistribution(tomlPath string) string {
	data, err := os.ReadFile(tomlPath)
	if err != nil {
		return ""
	}
	return parseLauncherDistribution(string(data))
}

func updateLauncherDistributionContent(existing, targetDist string) string {
	lineEnding := "\n"
	if strings.Contains(existing, "\r\n") {
		lineEnding = "\r\n"
	}

	replacement := `distribution = "` + targetDist + `"`
	if strings.TrimSpace(existing) == "" {
		return replacement + "\n"
	}

	rawLines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	replaced := false
	for i, rawLine := range rawLines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		codePart := trimmed
		commentSuffix := ""
		if idx := strings.IndexByte(trimmed, '#'); idx != -1 {
			codePart = strings.TrimSpace(trimmed[:idx])
			commentSuffix = " " + strings.TrimSpace(trimmed[idx:])
		}
		eqIdx := strings.IndexByte(codePart, '=')
		if eqIdx == -1 {
			continue
		}
		if strings.TrimSpace(codePart[:eqIdx]) == "distribution" {
			rawLines[i] = replacement + commentSuffix
			replaced = true
			break
		}
	}

	if !replaced {
		if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
			rawLines[len(rawLines)-1] = replacement
			rawLines = append(rawLines, "")
		} else {
			rawLines = append(rawLines, replacement)
		}
	}

	return strings.Join(rawLines, lineEnding)
}

func writeLauncherDistribution(tomlPath, targetDist string) error {
	existingBytes, err := os.ReadFile(tomlPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	updated := updateLauncherDistributionContent(string(existingBytes), targetDist)
	return os.WriteFile(tomlPath, []byte(updated), 0644)
}

func inspectPhoenixState(baseDir, resourcesPath string, entries []os.DirEntry) (hasPhoenix, phoenixActive bool, phoenixVersion string) {
	if entries == nil {
		var err error
		entries, err = os.ReadDir(baseDir)
		if err != nil {
			entries = nil
		}
	}

	for _, dir := range entries {
		if dir.IsDir() && strings.HasPrefix(dir.Name(), "phoenix-") {
			if dir.Name() > phoenixVersion {
				phoenixVersion = dir.Name()
			}
		}
	}

	dist := readLauncherDistribution(path.Join(baseDir, launcherSettingsFileName))
	hasPhoenix = phoenixVersion != "" || dist == launcherDistPhoenix
	phoenixActive = dist == launcherDistPhoenix || (hasPhoenix && resourcesPath == "")
	return hasPhoenix, phoenixActive, phoenixVersion
}

func isPhoenixExecutablePath(exePath string) bool {
	if exePath == "" {
		return false
	}
	lower := strings.ToLower(path.ToSlash(exePath))
	return strings.Contains(lower, "/phoenix-")
}

func (di *DiscordInstall) HasElectron() bool {
	return di != nil && di.resourcesPath != ""
}

func (di *DiscordInstall) RequireElectronError(action string) error {
	if di.hasPhoenix {
		return errors.New("Cannot " + action + ": this Discord install uses Phoenix (native Rust/GPUI) and has no Electron (app-*) folder.\nNative Rust builds cannot load Electron JS/asar mods like Lencord.\nSwitch back to the Electron build in Discord Settings -> Phoenix (or reinstall Discord) to use Lencord.")
	}
	return errors.New("Cannot " + action + ": no valid Discord Electron resources folder was found at " + di.path)
}

func (di *DiscordInstall) SwitchToElectron() error {
	if di == nil {
		return errors.New("no Discord install selected")
	}
	if !di.HasElectron() {
		return di.RequireElectronError("switch to Electron")
	}

	tomlPath := path.Join(di.path, launcherSettingsFileName)
	if err := writeLauncherDistribution(tomlPath, launcherDistApp); err != nil {
		return err
	}
	di.phoenixActive = false
	Log.Info("Switched Discord launcher distribution in", tomlPath, "to Electron (app)")
	return nil
}
