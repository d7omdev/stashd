import QtQuick

// Popup as a small normal window (X11, GNOME, or no layer-shell module).
// Go moves it to the cursor; on Hyprland it also runs hyprctl to place it.
PopupBase {
    popFull: false
}
