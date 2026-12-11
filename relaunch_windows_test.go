/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2026 Vendicated and Vencord contributors
 */

package main

import (
	"os"
	path "path/filepath"
	"testing"
)

func TestResolveWindowsRelaunchTarget(t *testing.T) {
	tmp := t.TempDir()
	rootLauncher := path.Join(tmp, "Discord.exe")
	electronExe := path.Join(tmp, "app-1.0.9273", "Discord.exe")
	electronRes := path.Join(tmp, "app-1.0.9273", "resources")
	phoenixExe := path.Join(tmp, "phoenix-2.0.101321", "Discord.exe")

	for _, dir := range []string{electronRes, path.Dir(phoenixExe)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{rootLauncher, electronExe, phoenixExe} {
		if err := os.WriteFile(f, []byte("exe"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	di := &DiscordInstall{
		path:          tmp,
		branch:        "stable",
		resourcesPath: electronRes,
		hasPhoenix:    true,
		phoenixActive: false,
	}
	info := &RunningDiscord{exe: phoenixExe, args: []string{"--some-phoenix-flag"}}

	gotExe, gotArgs := resolveWindowsRelaunchTarget(di, info)
	if gotExe != rootLauncher {
		t.Fatalf("resolveWindowsRelaunchTarget() = %q, want %q", gotExe, rootLauncher)
	}
	if gotArgs != nil {
		t.Fatalf("expected nil args when switching from phoenix exe, got %v", gotArgs)
	}

	if err := os.Remove(rootLauncher); err != nil {
		t.Fatal(err)
	}
	gotExe, _ = resolveWindowsRelaunchTarget(di, info)
	if gotExe != electronExe {
		t.Fatalf("fallback resolveWindowsRelaunchTarget() = %q, want %q", gotExe, electronExe)
	}
}
