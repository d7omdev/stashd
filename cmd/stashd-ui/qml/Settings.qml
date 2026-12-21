import QtQuick

// Settings page, shown over the clip list inside the main window.
// Data: appSettingsJson (from Go). Changes go back through send({op: "set", ...}).
Item {
    id: page
    required property var t                    // the main window: colours, fonts, send()
    property var cfg: JSON.parse(appSettingsJson)
    property var s: cfg.settings
    property var svc: cfg.service
    signal close()

    function set(key, value) { t.send({ op: "set", key: key, value: JSON.stringify(value) }) }
    function setService(patch) {
        var next = { maxHistory: svc.maxHistory, keepDays: svc.keepDays, excludedApps: svc.excludedApps, allowDuplicates: svc.allowDuplicates }
        for (var k in patch) next[k] = patch[k]
        t.send({ op: "setService", value: JSON.stringify(next) })
    }

    Keys.onEscapePressed: page.close()

    // header
    Item {
        id: head
        anchors { left: parent.left; right: parent.right; top: parent.top }
        height: 44
        Rectangle {
            id: back
            x: 10; width: 30; height: 30; radius: 9; anchors.verticalCenter: parent.verticalCenter
            color: backMa.containsMouse ? t.s2 : "transparent"
            Text { anchors.centerIn: parent; text: "‹"; color: t.fg; font { family: t.sans; pixelSize: 22 } }
            MouseArea { id: backMa; anchors.fill: parent; hoverEnabled: true; onClicked: page.close() }
        }
        Text {
            anchors { left: back.right; leftMargin: 6; verticalCenter: parent.verticalCenter }
            text: "Settings"; color: t.fg; font { family: t.sans; pixelSize: 14; weight: Font.DemiBold }
        }
        Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: t.line }
    }

    Flickable {
        id: flick
        anchors { left: parent.left; right: parent.right; top: head.bottom; bottom: parent.bottom }
        contentHeight: col.height + 40
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        // screenshots of the lower groups: STASHD_SETTINGS_SCROLL=1 scrolls to the end
        Component.onCompleted: if (appSettingsScroll) Qt.callLater(() => contentY = Math.max(0, contentHeight - height))

        Column {
            id: col
            x: 14; y: 12
            width: flick.width - 28
            spacing: 16

            // ---- General ----
            Group { title: "General"
                Row2 { label: "Pressing Enter pastes into the app you were using"; Toggle { checked: s.enter_to_paste; onToggled: (v) => set("enter_to_paste", v) } }
                Row2 { label: "Moving the pointer over a clip selects it"; Toggle { checked: s.hover_to_select; onToggled: (v) => set("hover_to_select", v) } }
                Row2 { label: "Esc clears the search before it closes the window"; Toggle { checked: s.clear_search_on_escape; onToggled: (v) => set("clear_search_on_escape", v) } }
                Row2 { label: "Links open in the browser on Ctrl+click"; Toggle { checked: s.open_links_with_browser; onToggled: (v) => set("open_links_with_browser", v) } }
                Row2 { label: "Start Stashd when I log in"; Toggle { checked: s.start_on_login; onToggled: (v) => set("start_on_login", v) } }
                Row2 { label: "Show Stashd in the tray"; Toggle { checked: s.minimize_to_tray; onToggled: (v) => set("minimize_to_tray", v) } }
                Row2 { label: "Clips in the tray menu"; enabled: s.minimize_to_tray; Stepper { value: s.tray_items_count; from: 1; to: 50; onCommit: (v) => set("tray_items_count", v) } }
            }

            // ---- Privacy ----
            Group { title: "Privacy"
                Row2 { label: "Skip copies from password managers"; Toggle { checked: s.skip_password_managers; onToggled: (v) => set("skip_password_managers", v) } }
                Row2 { label: "Pause history, so new copies aren't saved"; Toggle { checked: cfg.paused; onToggled: (v) => t.send({ op: "pause", value: JSON.stringify(v) }) } }
                Column {
                    width: parent.width; spacing: 6
                    Text { text: "Never save copies from these apps"; color: t.fg; font { family: t.sans; pixelSize: 12 } }
                    Field {
                        width: parent.width
                        text: (svc.excludedApps || []).join(", ")
                        placeholder: "keepassxc, bitwarden, 1password"
                        onCommit: (v) => setService({ excludedApps: v.split(",").map(x => x.trim()).filter(x => x.length) })
                    }
                }
            }

            // ---- Storage ----
            Group { title: "Storage"
                Row2 { label: "Keep at most this many clips"; Stepper { value: svc.maxHistory; from: 0; to: 100000; step: 50; zeroText: "No limit"; onCommit: (v) => setService({ maxHistory: v }) } }
                Row2 { label: "Delete clips older than this many days"; Stepper { value: svc.keepDays; from: 0; to: 3650; step: 1; zeroText: "Never"; onCommit: (v) => setService({ keepDays: v }) } }
                Row2 { label: "Keep a copy each time I copy the same thing"; Toggle { checked: svc.allowDuplicates; onToggled: (v) => setService({ allowDuplicates: v }) } }
                Row2 { label: "Ask before deleting a pinned clip"; Toggle { checked: s.protect_pinned_items; onToggled: (v) => set("protect_pinned_items", v) } }
                Text { width: parent.width; wrapMode: Text.Wrap; text: "Pinned clips are always kept, whatever the limits above."; color: t.mut; font { family: t.sans; pixelSize: 11 } }
            }

            // ---- Appearance ----
            Group { title: "Appearance"
                Row2 { label: "Theme"
                    Rectangle {
                      width: themeRow.width + 4; height: 30; radius: 10
                      color: t.dark ? "#121216" : "#e6e6eb"
                      border.color: t.line; border.width: 1
                      Row {
                        id: themeRow; x: 2; y: 2
                        spacing: 2
                        Repeater {
                            model: [["system", "System"], ["dark", "Dark"], ["light", "Light"]]
                            Rectangle {
                                width: 58; height: 26; radius: 8
                                color: s.theme === modelData[0] ? (t.dark ? "#2c2c35" : "#ffffff") : "transparent"
                                border.color: s.theme === modelData[0] ? (t.dark ? Qt.rgba(1,1,1,.08) : Qt.rgba(0,0,0,.08)) : "transparent"
                                Text { anchors.centerIn: parent; text: modelData[1]; color: s.theme === modelData[0] ? t.fg : t.mut; font { family: t.sans; pixelSize: 12; weight: Font.Medium } }
                                MouseArea { anchors.fill: parent; onClicked: set("theme", modelData[0]) }
                            }
                        }
                      }
                    }
                }
                Column {
                    width: parent.width; spacing: 8
                    Text { text: "Accent colour, used for the selection and switches"; color: t.fg; font { family: t.sans; pixelSize: 12 } }
                    Row {
                        spacing: 8
                        Repeater {
                            model: cfg.accents
                            Rectangle {
                                width: 24; height: 24; radius: 12; color: modelData
                                border.width: s.accent_color === modelData ? 2 : 0
                                border.color: t.fg
                                Rectangle { anchors.centerIn: parent; visible: s.accent_color === modelData; width: 8; height: 8; radius: 4; color: "#ffffff" }
                                MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: set("accent_color", modelData) }
                            }
                        }
                    }
                }
                Row2 { label: "Compact rows"; Toggle { checked: s.compact_mode; onToggled: (v) => set("compact_mode", v) } }
            }

            // ---- Shortcuts ----
            Group { title: "Shortcuts"
                Row2 { label: "Open the popup at the cursor"; Text { text: s.popup_shortcut; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
                Row2 { label: "Open this window"; Text { text: s.window_shortcut; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
                Text {
                    width: parent.width; wrapMode: Text.Wrap; color: t.mut; font { family: t.sans; pixelSize: 11 }
                    text: "Your desktop owns global shortcuts. On Hyprland, add these lines to hyprland.conf:"
                }
                Rectangle {
                    width: parent.width; height: bind.implicitHeight + 16; radius: 8; color: t.dark ? "#121216" : "#f1f1f4"
                    border.color: t.line; border.width: 1
                    Text {
                        id: bind; x: 10; y: 8; width: parent.width - 20; wrapMode: Text.WrapAnywhere
                        color: t.fg; font { family: t.mono; pixelSize: 11 }
                        text: "bind = SUPER, V, exec, stashd popup\nbind = SUPER SHIFT, V, exec, stashd toggle"
                    }
                }
                Row2 { label: "Paste clip 1 to 9"; Text { text: "1 – 9"; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
                Row2 { label: "Paste as plain text"; Text { text: "Shift+Enter"; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
                Row2 { label: "Pin or unpin"; Text { text: "Ctrl+P"; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
                Row2 { label: "Delete a clip"; Text { text: "Del"; color: t.mut; font { family: t.mono; pixelSize: 12 } } }
            }

            Text {
                width: parent.width; horizontalAlignment: Text.AlignHCenter
                text: "Stashd " + cfg.version + ", built on clipse by savedra1"
                color: t.mut; font { family: t.sans; pixelSize: 10 }
            }
        }
    }

    // ---------- small building blocks ----------
    component Group: Column {
        property string title
        default property alias rows: body.data
        width: col.width; spacing: 6
        Text { text: title.toUpperCase(); color: t.mut; font { family: t.sans; pixelSize: 10; weight: Font.DemiBold; letterSpacing: 0.8 } leftPadding: 4 }
        Rectangle {
            width: parent.width; height: body.height + 20; radius: 12
            color: t.s1
            border.color: t.dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.07); border.width: 1
            Rectangle { x: 12; width: parent.width - 24; y: 1; height: 1; color: t.hi }
            Column { id: body; x: 12; y: 10; width: parent.width - 24; spacing: 12 }
        }
    }
    component Row2: Item {
        property string label
        default property alias control: slot.data
        width: parent.width; height: Math.max(lbl.implicitHeight, 26)
        opacity: enabled ? 1 : 0.45
        Text {
            id: lbl; anchors { left: parent.left; right: slot.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
            text: label; color: t.fg; wrapMode: Text.Wrap; font { family: t.sans; pixelSize: 12 }
        }
        Item { id: slot; anchors { right: parent.right; verticalCenter: parent.verticalCenter } width: childrenRect.width; height: childrenRect.height }
    }
    component Stepper: Row {
        id: st
        property int value: 0
        property int from: 0
        property int to: 100
        property int step: 1
        property string zeroText: ""
        signal commit(int v)
        spacing: 4
        function bump(d) { var v = Math.max(from, Math.min(to, value + d)); if (v !== value) commit(v) }
        Rectangle { width: 24; height: 24; radius: 7; color: t.s2; Text { anchors.centerIn: parent; text: "−"; color: t.fg; font.pixelSize: 14 } MouseArea { anchors.fill: parent; onClicked: st.bump(-st.step) } }
        Rectangle {
            width: 66; height: 24; radius: 7; color: t.dark ? "#121216" : "#f1f1f4"; border.color: t.line; border.width: 1
            TextInput {
                anchors.fill: parent; horizontalAlignment: TextInput.AlignHCenter; verticalAlignment: TextInput.AlignVCenter
                text: st.value === 0 && st.zeroText ? st.zeroText : st.value
                color: t.fg; font { family: t.sans; pixelSize: 12 }
                validator: IntValidator { bottom: st.from; top: st.to }
                onActiveFocusChanged: if (activeFocus) selectAll()
                onEditingFinished: { var v = parseInt(text); if (!isNaN(v) && v !== st.value) st.commit(v) }
            }
        }
        Rectangle { width: 24; height: 24; radius: 7; color: t.s2; Text { anchors.centerIn: parent; text: "+"; color: t.fg; font.pixelSize: 14 } MouseArea { anchors.fill: parent; onClicked: st.bump(st.step) } }
    }
    component Field: Rectangle {
        id: fld
        property string text
        property string placeholder
        signal commit(string v)
        height: 30; radius: 8; color: t.dark ? "#121216" : "#f1f1f4"; border.color: inp.activeFocus ? Qt.rgba(t.acc.r, t.acc.g, t.acc.b, .6) : t.line; border.width: 1
        TextInput {
            id: inp; anchors { fill: parent; leftMargin: 10; rightMargin: 10 } verticalAlignment: TextInput.AlignVCenter
            text: fld.text; color: t.fg; clip: true; font { family: t.sans; pixelSize: 12 }
            onEditingFinished: if (text !== fld.text) fld.commit(text)
            Text { visible: !inp.text && !inp.activeFocus; text: fld.placeholder; color: t.mut; font: inp.font; anchors.verticalCenter: parent.verticalCenter }
        }
    }
}
