/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2026 Vendicated and Vencord contributors
 */

package main

import (
	"os"
	path "path/filepath"
	"runtime"
	"testing"
)

func TestParseLauncherDistribution(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{name: "empty", content: "", want: ""},
		{name: "phoenix double quotes", content: "distribution = \"phoenix\"\n", want: "phoenix"},
		{name: "app single quotes with crlf", content: "distribution = 'app'\r\n", want: "app"},
		{name: "commented out", content: "# distribution = \"phoenix\"\n", want: ""},
		{name: "inline comment and spaces", content: "  distribution  =  \"Phoenix\" # early access\n", want: "phoenix"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseLauncherDistribution(tc.content); got != tc.want {
				t.Fatalf("parseLauncherDistribution() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUpdateLauncherDistributionContent(t *testing.T) {
	updated := updateLauncherDistributionContent("distribution = \"phoenix\"\r\nother = true\r\n", launcherDistApp)
	want := "distribution = \"app\"\r\nother = true\r\n"
	if updated != want {
		t.Fatalf("updateLauncherDistributionContent() = %q, want %q", updated, want)
	}

	created := updateLauncherDistributionContent("", launcherDistApp)
	if created != "distribution = \"app\"\n" {
		t.Fatalf("created content = %q", created)
	}
}

func TestInspectPhoenixAndSwitch(t *testing.T) {
	tmp := t.TempDir()
	electronRes := path.Join(tmp, "app-1.0.9273", "resources")
	if err := os.MkdirAll(electronRes, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path.Join(electronRes, "app.asar"), []byte("asar"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(path.Join(tmp, "phoenix-2.0.101321"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path.Join(tmp, launcherSettingsFileName), []byte("distribution = \"phoenix\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	hasPhoenix, active, ver := inspectPhoenixState(tmp, electronRes, nil)
	if !hasPhoenix || !active || ver != "phoenix-2.0.101321" {
		t.Fatalf("unexpected phoenix state: has=%v active=%v ver=%q", hasPhoenix, active, ver)
	}

	di := &DiscordInstall{
		path:           tmp,
		branch:         "stable",
		resourcesPath:  electronRes,
		hasPhoenix:     hasPhoenix,
		phoenixActive:  active,
		phoenixVersion: ver,
	}
	if err := di.SwitchToElectron(); err != nil {
		t.Fatalf("SwitchToElectron failed: %v", err)
	}
	if di.phoenixActive {
		t.Fatalf("expected phoenixActive to become false")
	}
	if got := readLauncherDistribution(path.Join(tmp, launcherSettingsFileName)); got != launcherDistApp {
		t.Fatalf("launcher_settings.toml distribution = %q, want %q", got, launcherDistApp)
	}

	phoenixOnly := &DiscordInstall{
		path:           tmp,
		branch:         "stable",
		hasPhoenix:     true,
		phoenixActive:  true,
		phoenixVersion: ver,
	}
	if err := phoenixOnly.SwitchToElectron(); err == nil {
		t.Fatalf("expected error switching phoenix-only install")
	}

	if runtime.GOOS == "windows" {
		if parsed := ParseDiscord(tmp, "stable"); parsed == nil || !parsed.hasPhoenix || parsed.phoenixActive {
			t.Fatalf("unexpected ParseDiscord result after switching: %+v", parsed)
		}
	}
}
