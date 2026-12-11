# Lencord Installer

The Lencord Installer allows you to install **[Lencord](https://github.com/lupixele/Lencord)** — a custom synced fork of [Vencord](https://github.com/Vendicated/Vencord) featuring the built-in Keybinds plugin, instant global theme toggle, and automated upstream updates.

## Usage

Download the latest release for Windows or Linux from [GitHub Releases](https://github.com/lupixele/LencordInstaller/releases/latest) (`LencordInstaller.exe` / `LencordInstallerCli.exe` / `LencordInstaller-linux` / `LencordInstallerCli-linux`).

### Discord Phoenix (Rust) Compatibility

Discord's **Phoenix** client is a native Rust/GPUI rewrite with no Electron runtime or `resources/app.asar`, so Electron JavaScript/CSS client mods (Lencord/Vencord) cannot inject into Phoenix itself.

When Discord has both an Electron (`app-*`) build and Phoenix (`phoenix-*`) installed (for example after toggling **Switch to Phoenix** in Discord), Lencord Installer detects `launcher_settings.toml` (`distribution = "phoenix"`), flags it as `[Phoenix / Rust]`, switches `distribution` back to `"app"` on Install/Repair (or via **Switch to Electron** / `-switch-electron`), and relaunches the Electron client so Lencord remains active.

## Attribution

Forked from **[Vencord/Installer](https://github.com/Vencord/Installer)** by Vendicated and contributors under **GPL-3.0-or-later**. Thanks to the Vencord team for the original installer and client mod.

## Building from source

### Prerequisites 

You need to install the [Go programming language](https://go.dev/doc/install) and GCC, the GNU Compiler Collection (MinGW on Windows)

<details>
<summary>Additionally, if you're using Linux, you have to install some additional dependencies:</summary>

The Linux GUI uses the x86-64 GLFW and ImGui libraries bundled with cimgui-go.

```sh
apt install -y libgl-dev libx11-dev
dnf install libglvnd-devel libX11-devel
```

</details>

### Building

#### Install dependencies

```sh
go mod tidy
```

#### Build the GUI

On Linux the same binary selects X11 or Wayland at startup.

```sh
make GUI=1
```

#### Build the CLI
```sh
make
```

You might want to pass some flags to this command to get a better build.
See [the GitHub workflow](https://github.com/lupixele/LencordInstaller/blob/main/.github/workflows/release.yml) for what flags we pass or if you want more precise instructions
