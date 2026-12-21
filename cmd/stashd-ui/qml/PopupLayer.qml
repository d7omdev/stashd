import QtQuick
import org.kde.layershell 1.0 as LayerShell

// Popup hosted as a full-output overlay layer surface (Hyprland, Sway, KWin, Niri...).
PopupBase {
    id: lp
    popFull: true
    // Go turns this off right before hiding: an unmapped surface that still asks for
    // exclusive keyboard keeps focus on sway, so the app underneath never gets it back.
    property bool wantKeyboard: true
    LayerShell.Window.scope: "stashd-popup"
    LayerShell.Window.layer: LayerShell.Window.LayerOverlay
    LayerShell.Window.anchors: LayerShell.Window.AnchorTop | LayerShell.Window.AnchorBottom | LayerShell.Window.AnchorLeft | LayerShell.Window.AnchorRight
    LayerShell.Window.exclusionZone: -1
    LayerShell.Window.keyboardInteractivity: wantKeyboard ? LayerShell.Window.KeyboardInteractivityExclusive : LayerShell.Window.KeyboardInteractivityNone
    LayerShell.Window.activateOnShow: true
}
