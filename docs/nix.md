# Nix and NixOS

Stashd provides a Nix flake for `x86_64-linux` and `aarch64-linux` (built against `nixpkgs-unstable`).

## Adding the flake

Add Stashd to your `flake.nix` inputs:

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

    stashd = {
      url = "github:d7omdev/stashd";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };
}
```

## Packages

The flake exposes two package outputs (both pointing to the same derivation):

| Output | Description |
| --- | --- |
| `packages.<system>.default` | Alias for `stashd` |
| `packages.<system>.stashd` | `stashd` and `stashd-ui`, desktop entry, icons, and runtime wrappers |

The package wraps Qt 6, `layer-shell-qt`, and the clipboard/paste helpers (`wl-clipboard`, `wtype`, `xclip`, `xdotool`) into its runtime environment, so you don't need to install them separately.

Try it directly:

```sh
nix run github:d7omdev/stashd
```

Or add it to your system/Home Manager packages:

```nix
environment.systemPackages = [
  inputs.stashd.packages.${pkgs.stdenv.hostPlatform.system}.default
];
```

## NixOS module

The flake provides `nixosModules.default` (alias for `nixosModules.stashd`).

Import it in your `nixosConfigurations`:

```nix
outputs = { self, nixpkgs, stashd, ... }: {
  nixosConfigurations.my-host = nixpkgs.lib.nixosSystem {
    system = "x86_64-linux";
    modules = [
      stashd.nixosModules.default
      ./configuration.nix
    ];
  };
};
```

### Basic usage

```nix
{
  services.stashd.enable = true;
}
```

Enabling the module installs the package and sets up a `stashd` systemd user service under `graphical-session.target`. You still need to bind `stashd popup` and `stashd toggle` in your compositor (see the [README](../README.md#set-up-your-shortcut)).

### Declarative configuration and theming

You can also manage `settings.json`, `config.json`, environment variables, and dark-theme QML styling directly from NixOS:

```nix
{
  services.stashd = {
    enable = true;
    enableTray = true;
    compositorDecorations = true;

    settings = {
      theme = "dark";
      accent_color = "#78a9ff";
      compact_mode = true;
    };

    config = {
      maxHistory = 500;
      deleteAfter = 0;
      excludedApps = [ "keepassxc" ];
      allowDuplicates = false;
    };

    style = {
      popup = {
        background = "#161616";
        opacity = 0.95;
        radius = 10;
        shadow = false;
      };
      fonts = {
        sans = "Inter";
        mono = "JetBrains Mono";
      };
    };

    extraEnvironment = {
      # Example: disable layer-shell if your compositor has issues with it
      # STASHD_NO_LAYER_SHELL = "1";
    };
  };
}
```

> **Note:** Setting `settings` or `config` generates read-only files in the Nix store and wires them up via `STASHD_SETTINGS_FILE` and `STASHD_CONFIG_FILE`, leaving `~/.config/stashd` untouched. If you prefer changing settings from the UI or `stashd set`, leave those options unset.

### Module options

| Option | Type | Default | Description |
| --- | --- | --- | --- |
| `services.stashd.enable` | bool | `false` | Install Stashd and enable its systemd user service |
| `services.stashd.package` | package | flake `stashd` | Base Stashd package to use |
| `services.stashd.finalPackage` | package | *(read-only)* | Final wrapped package with config, style, and env applied |
| `services.stashd.systemdTarget` | string | `"graphical-session.target"` | Systemd user target that starts and stops the daemon |
| `services.stashd.enableTray` | bool | `true` | Show the tray icon (`false` sets `STASHD_NO_TRAY=1`) |
| `services.stashd.compositorDecorations` | null or bool | `null` | Let the compositor draw decorations and turn off client-side shadows |
| `services.stashd.settings` | attrset (JSON) | `{ }` | Declarative `settings.json` passed via `STASHD_SETTINGS_FILE` |
| `services.stashd.config` | attrset (JSON) | `{ }` | Declarative `config.json` passed via `STASHD_CONFIG_FILE` |
| `services.stashd.style.popup.*` | — | `null` | Popup overrides: `background` (hex), `opacity` (0.0–1.0), `radius` (px), `shadow` (bool) |
| `services.stashd.style.colors.*` | null or string | `null` | Dark-theme hex colors: `background`, `surface`, `surfaceAlt`, `well`, `fg`, `muted`, `border` |
| `services.stashd.style.fonts.*` | null or string | `null` | Font families: `sans`, `mono`, `arabic` |
| `services.stashd.extraEnvironment` | attrs of string | `{ }` | Extra env vars wrapped into `stashd` and `stashd-ui` (overridable per invocation) |
