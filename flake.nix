{
  description = "Stashd - fast, native clipboard manager for Linux";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        stashd = pkgs.buildGoModule (finalAttrs: {
          pname = "stashd";
          version = "0.1.1";

          src = pkgs.lib.fileset.toSource {
            root = ./.;
            fileset = pkgs.lib.fileset.unions [
              ./go.mod
              ./go.sum
              ./cmd
              ./internal
              ./packaging
              ./LICENSE
              ./third_party/clipse-LICENSE
              ./third_party/hugeicons-LICENSE
            ];
          };

          vendorHash = "sha256-a7vNN9mhkx+cH/mmJeJa0Ykhm6CfIYc4LplO79Lubp4=";

          subPackages = [
            "cmd/stashd"
            "cmd/stashd-ui"
          ];

          ldflags = [
            "-s"
            "-w"
            "-X main.version=${finalAttrs.version}"
          ];

          checkPhase = ''
            runHook preCheck
            go test ./internal/... ./cmd/stashd
            runHook postCheck
          '';

          nativeBuildInputs = [
            pkgs.pkg-config
            pkgs.qt6.wrapQtAppsHook
          ];

          overrideModAttrs = old: {
            nativeBuildInputs = pkgs.lib.remove pkgs.qt6.wrapQtAppsHook old.nativeBuildInputs;
          };

          buildInputs = [
            pkgs.qt6.qtbase
            pkgs.qt6.qtdeclarative
            pkgs.qt6.qtsvg
            pkgs.qt6.qtwayland
            pkgs.kdePackages.layer-shell-qt
            pkgs.libx11
            pkgs.libxfixes
          ];

          qtWrapperArgs = [
            "--prefix"
            "QML_IMPORT_PATH"
            ":"
            "${pkgs.kdePackages.layer-shell-qt}/${pkgs.qt6.qtbase.qtQmlPrefix}"
            "--suffix"
            "PATH"
            ":"
            (pkgs.lib.makeBinPath [
              pkgs.wl-clipboard
              pkgs.wtype
              pkgs.xclip
              pkgs.xdotool
            ])
          ];

          postInstall = ''
            install -Dm644 packaging/stashd.desktop $out/share/applications/dev.d7om.Stashd.desktop
            substituteInPlace $out/share/applications/dev.d7om.Stashd.desktop \
              --replace-fail "Exec=stashd" "Exec=$out/bin/stashd"
            install -Dm644 packaging/stashd.svg $out/share/icons/hicolor/scalable/apps/stashd.svg
            install -Dm644 packaging/dev.d7om.Stashd.metainfo.xml $out/share/metainfo/dev.d7om.Stashd.metainfo.xml
            install -Dm644 LICENSE $out/share/licenses/stashd/LICENSE
            install -Dm644 third_party/clipse-LICENSE $out/share/licenses/stashd/clipse-LICENSE
            install -Dm644 third_party/hugeicons-LICENSE $out/share/licenses/stashd/hugeicons-LICENSE
          '';

          passthru.qmlDir = ./cmd/stashd-ui/qml;

          meta = {
            description = "Fast, native clipboard manager for Linux with a popup at your cursor";
            homepage = "https://github.com/d7omdev/stashd";
            license = pkgs.lib.licenses.mit;
            mainProgram = "stashd";
            platforms = pkgs.lib.platforms.linux;
          };
        });

        default = stashd;
      });

      nixosModules = rec {
        stashd =
          {
            config,
            lib,
            pkgs,
            ...
          }:
          let
            cfg = config.services.stashd;
            jsonFormat = pkgs.formats.json { };

            effectiveSettings =
              cfg.settings
              // lib.optionalAttrs (cfg.compositorDecorations != null) {
                compositor_decorations = cfg.compositorDecorations;
              };

            hasSettings = effectiveSettings != { };
            hasConfig = cfg.config != { };

            settingsFile = jsonFormat.generate "stashd-settings.json" effectiveSettings;
            configFile = jsonFormat.generate "stashd-config.json" cfg.config;

            s = cfg.style;
            popupBg = if s.popup.background != null then s.popup.background else "#1c1c22";

            qmlStr = builtins.toJSON;
            patchQml =
              file: replacements:
              lib.optionalString (replacements != [ ]) (
                lib.concatStringsSep " \\\n" (
                  [ ''substituteInPlace "$out"/${lib.escapeShellArg file}'' ]
                  ++ map (
                    r: "  --replace-fail ${lib.escapeShellArg r.from} ${lib.escapeShellArg r.to}"
                  ) replacements
                )
              );

            popupGlassDark =
              if s.popup.opacity != null then
                "Qt.alpha(${qmlStr popupBg}, ${toString s.popup.opacity})"
              else
                "Qt.alpha(${qmlStr popupBg}, appDemoBackdrop ? .96 : .95)";
            popupGlassLight =
              if s.popup.opacity != null then
                "Qt.alpha(\"#ffffff\", ${toString s.popup.opacity})"
              else
                "Qt.rgba(1, 1, 1, .97)";

            popupReplacements =
              lib.optionals (s.popup.background != null || s.popup.opacity != null) [
                {
                  from = "readonly property color glass: theme.dark ? Qt.rgba(28/255, 28/255, 34/255, appDemoBackdrop ? .96 : .95) : Qt.rgba(1, 1, 1, .97)";
                  to = "readonly property color glass: theme.dark ? ${popupGlassDark} : ${popupGlassLight}";
                }
              ]
              ++ lib.optionals (s.popup.shadow != null) [
                {
                  from = "model: appCompositorDecorations ? 0 : 11";
                  to = "model: ${if s.popup.shadow then "11" else "0"}";
                }
              ]
              ++ lib.optionals (s.popup.radius != null) [
                {
                  from = "radius: 16;";
                  to = "radius: ${toString s.popup.radius};";
                }
                {
                  from = "radius: 16 + g";
                  to = "radius: ${toString s.popup.radius} + g";
                }
              ]
              ++ lib.optionals (s.colors.surfaceAlt != null) [
                {
                  from = ''Theme { id: theme; s2: dark ? "#2c2c35"'';
                  to = "Theme { id: theme; s2: dark ? ${qmlStr s.colors.surfaceAlt}";
                }
              ]
              ++ lib.optionals (s.colors.border != null) [
                {
                  from = "border.color: theme.dark ? Qt.rgba(1,1,1,.09)";
                  to = "border.color: theme.dark ? ${qmlStr s.colors.border}";
                }
              ];

            themeReplacements =
              lib.optionals (s.colors.surface != null) [
                {
                  from = ''property color s1: dark ? "#1a1a20"'';
                  to = "property color s1: dark ? ${qmlStr s.colors.surface}";
                }
              ]
              ++ lib.optionals (s.colors.surfaceAlt != null) [
                {
                  from = ''property color s2: dark ? "#23232b"'';
                  to = "property color s2: dark ? ${qmlStr s.colors.surfaceAlt}";
                }
              ]
              ++ lib.optionals (s.colors.well != null) [
                {
                  from = ''readonly property color well: dark ? "#121216"'';
                  to = "readonly property color well: dark ? ${qmlStr s.colors.well}";
                }
              ]
              ++ lib.optionals (s.colors.background != null) [
                {
                  from = ''readonly property color page: dark ? "#141418"'';
                  to = "readonly property color page: dark ? ${qmlStr s.colors.background}";
                }
              ]
              ++ lib.optionals (s.colors.fg != null) [
                {
                  from = ''readonly property color fg: dark ? "#ececf2"'';
                  to = "readonly property color fg: dark ? ${qmlStr s.colors.fg}";
                }
              ]
              ++ lib.optionals (s.colors.muted != null) [
                {
                  from = ''readonly property color mut: dark ? "#8b8b98"'';
                  to = "readonly property color mut: dark ? ${qmlStr s.colors.muted}";
                }
              ]
              ++ lib.optionals (s.colors.border != null) [
                {
                  from = "readonly property color line: dark ? Qt.rgba(1,1,1,.06)";
                  to = "readonly property color line: dark ? ${qmlStr s.colors.border}";
                }
                {
                  from = "readonly property color ring: dark ? Qt.rgba(1,1,1,.07)";
                  to = "readonly property color ring: dark ? ${qmlStr s.colors.border}";
                }
              ]
              ++ lib.optionals (s.fonts.sans != null) [
                {
                  from = ''readonly property string sans: "Inter"'';
                  to = "readonly property string sans: ${qmlStr s.fonts.sans}";
                }
              ]
              ++ lib.optionals (s.fonts.mono != null) [
                {
                  from = ''readonly property string mono: "JetBrains Mono"'';
                  to = "readonly property string mono: ${qmlStr s.fonts.mono}";
                }
              ]
              ++ lib.optionals (s.fonts.arabic != null) [
                {
                  from = ''readonly property string arabic: "Noto Sans Arabic"'';
                  to = "readonly property string arabic: ${qmlStr s.fonts.arabic}";
                }
              ];

            mainReplacements = lib.optionals (s.colors.background != null) [
              {
                from = ''GradientStop { position: 0; color: theme.dark ? "#17171c"'';
                to = "GradientStop { position: 0; color: theme.dark ? ${qmlStr s.colors.background}";
              }
              {
                from = ''GradientStop { position: 1; color: theme.dark ? "#111115"'';
                to = "GradientStop { position: 1; color: theme.dark ? ${qmlStr s.colors.background}";
              }
            ];

            hasStyle = popupReplacements != [ ] || themeReplacements != [ ] || mainReplacements != [ ];

            qmlDir = pkgs.runCommand "stashd-qml" { } ''
              cp -r ${cfg.package.qmlDir or ./cmd/stashd-ui/qml} $out
              chmod -R u+w $out

              ${patchQml "PopupBase.qml" popupReplacements}
              ${patchQml "Theme.qml" themeReplacements}
              ${patchQml "Main.qml" mainReplacements}
            '';

            wrapperArgs =
              lib.concatLists (
                lib.mapAttrsToList (name: value: [
                  "--set-default"
                  name
                  value
                ]) cfg.extraEnvironment
              )
              ++ lib.optionals hasSettings [
                "--set-default"
                "STASHD_SETTINGS_FILE"
                "${settingsFile}"
              ]
              ++ lib.optionals hasConfig [
                "--set-default"
                "STASHD_CONFIG_FILE"
                "${configFile}"
              ]
              ++ lib.optionals hasStyle [
                "--set-default"
                "STASHD_QML_DIR"
                "${qmlDir}"
              ];

            needsWrap = wrapperArgs != [ ];

            finalPackage =
              if !needsWrap then
                cfg.package
              else
                pkgs.symlinkJoin {
                  name = "${cfg.package.pname or "stashd"}-wrapped-${cfg.package.version or "0"}";
                  paths = [ cfg.package ];
                  nativeBuildInputs = [ pkgs.makeBinaryWrapper ];
                  postBuild = ''
                    for bin in stashd stashd-ui; do
                      rm -f "$out/bin/$bin"
                      makeWrapper "${cfg.package}/bin/$bin" "$out/bin/$bin" \
                        ${lib.escapeShellArgs wrapperArgs}
                    done
                    if [ -L "$out/share/applications/dev.d7om.Stashd.desktop" ]; then
                      rm "$out/share/applications/dev.d7om.Stashd.desktop"
                      cp "${cfg.package}/share/applications/dev.d7om.Stashd.desktop" \
                        "$out/share/applications/dev.d7om.Stashd.desktop"
                      chmod u+w "$out/share/applications/dev.d7om.Stashd.desktop"
                      substituteInPlace "$out/share/applications/dev.d7om.Stashd.desktop" \
                        --replace-fail "${cfg.package}/bin/stashd" "$out/bin/stashd"
                    fi
                  '';
                  meta = cfg.package.meta or { mainProgram = "stashd"; };
                };
          in
          {
            options.services.stashd = {
              enable = lib.mkEnableOption "Stashd clipboard history daemon";

              package = lib.mkOption {
                type = lib.types.package;
                default = self.packages.${pkgs.stdenv.hostPlatform.system}.stashd;
                defaultText = lib.literalExpression "stashd.packages.\${pkgs.stdenv.hostPlatform.system}.stashd";
                description = "The base stashd package to use.";
              };

              finalPackage = lib.mkOption {
                type = lib.types.package;
                readOnly = true;
                default = finalPackage;
                description = "The final wrapped stashd package with settings, config, and style applied.";
              };

              systemdTarget = lib.mkOption {
                type = lib.types.str;
                default = "graphical-session.target";
                description = "Systemd user target that starts and stops the stashd daemon.";
              };

              enableTray = lib.mkOption {
                type = lib.types.bool;
                default = true;
                description = "Whether to show the system tray icon. When false, sets STASHD_NO_TRAY=1.";
              };

              compositorDecorations = lib.mkOption {
                type = lib.types.nullOr lib.types.bool;
                default = null;
                description = ''
                  Whether to let the compositor draw window decorations and disable
                  client-side shadows (on both the main window and the popup).
                '';
              };

              settings = lib.mkOption {
                type = jsonFormat.type;
                default = { };
                example = {
                  theme = "dark";
                  accent_color = "#78a9ff";
                  compact_mode = true;
                };
                description = ''
                  Declarative `settings.json` options wrapped into the package via
                  `STASHD_SETTINGS_FILE` (leaves `~/.config` untouched).
                '';
              };

              config = lib.mkOption {
                type = jsonFormat.type;
                default = { };
                example = {
                  maxHistory = 500;
                  deleteAfter = 0;
                  excludedApps = [ "keepassxc" ];
                  allowDuplicates = false;
                };
                description = ''
                  Declarative `config.json` options wrapped into the package via
                  `STASHD_CONFIG_FILE` (leaves `~/.config` untouched).
                '';
              };

              style = {
                popup = {
                  opacity = lib.mkOption {
                    type = lib.types.nullOr lib.types.number;
                    default = null;
                    example = 1.0;
                    description = "Popup card background opacity (0.0 to 1.0).";
                  };

                  shadow = lib.mkOption {
                    type = lib.types.nullOr lib.types.bool;
                    default = null;
                    example = false;
                    description = "Explicitly enable or disable the popup client-side shadow.";
                  };

                  background = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    example = "#161616";
                    description = "Popup card background hex color (dark theme).";
                  };

                  radius = lib.mkOption {
                    type = lib.types.nullOr lib.types.int;
                    default = null;
                    example = 10;
                    description = "Popup card corner radius in pixels.";
                  };
                };

                colors = {
                  background = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Main window background hex color (dark theme).";
                  };
                  surface = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Primary surface hex color (dark theme).";
                  };
                  surfaceAlt = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Secondary / hover surface hex color (dark theme).";
                  };
                  well = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Recessed input / well hex color (dark theme).";
                  };
                  fg = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Primary foreground text hex color (dark theme).";
                  };
                  muted = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Muted / secondary text hex color (dark theme).";
                  };
                  border = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Border / divider hex color (dark theme).";
                  };
                };

                fonts = {
                  sans = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Interface sans-serif font family.";
                  };
                  mono = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Monospace font family for code and paths.";
                  };
                  arabic = lib.mkOption {
                    type = lib.types.nullOr lib.types.str;
                    default = null;
                    description = "Arabic / RTL font family.";
                  };
                };
              };

              extraEnvironment = lib.mkOption {
                type = lib.types.attrsOf lib.types.str;
                default = { };
                example = {
                  STASHD_NO_LAYER_SHELL = "1";
                };
                description = ''
                  Extra environment variables wrapped into the `stashd` and `stashd-ui`
                  binaries (applies to both the user service and CLI/keybind invocations;
                  overridable per invocation).
                '';
              };
            };

            config = lib.mkIf cfg.enable {
              environment.systemPackages = [ finalPackage ];

              systemd.user.services.stashd = {
                description = "Stashd clipboard history";
                partOf = [ cfg.systemdTarget ];
                after = [ cfg.systemdTarget ];
                wantedBy = [ cfg.systemdTarget ];
                enableDefaultPath = false;

                environment = lib.optionalAttrs (
                  !cfg.enableTray && !(cfg.extraEnvironment ? STASHD_NO_TRAY)
                ) {
                  STASHD_NO_TRAY = "1";
                };

                serviceConfig = {
                  ExecStartPre = "-${lib.getExe finalPackage} quit-ui";
                  ExecStart = "${lib.getExe finalPackage} daemon";
                  Restart = "on-failure";
                  RestartSec = 2;
                };
              };
            };
          };

        default = stashd;
      };
    };
}
