import QtQuick
import QtQuick.Window
import QtQuick.Effects

// Stashd main window. Ember layout, native depth. Data comes from Go:
//   clips    - list model (roles below)
//   control  - command channel: control.setData(control.index(0,0), JSON, 0x0100)
//   app      - context map: { theme, accent, demoBackdrop }
Window {
    id: win
    width: 468; height: 716
    visible: appShowWindow
    flags: Qt.FramelessWindowHint | Qt.Window
    color: "transparent"
    title: "Stashd"

    // ---------- theme ----------
    property bool dark: appTheme === "system" ? Qt.styleHints.colorScheme !== Qt.ColorScheme.Light : appTheme !== "light"
    property color acc: appAccent
    readonly property color s0: dark ? "#121216" : "#f6f6f8"
    readonly property color s1: dark ? "#1a1a20" : "#ffffff"
    readonly property color s2: dark ? "#23232b" : "#eeeef2"
    readonly property color fg: dark ? "#ececf2" : "#17171c"
    readonly property color mut: dark ? "#8b8b98" : "#55555f"
    readonly property color line: dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.09)
    readonly property color hi: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(1,1,1,.9)
    readonly property string sans: "Inter"
    readonly property string arabic: "Noto Sans Arabic"
    readonly property string mono: "JetBrains Mono"
    readonly property int pad: 30   // room for the shadow around the card
    property bool settingsOpen: appOpenSettings
    property bool previewOpen: false
    // Opening a page must move keyboard focus into it, or keys keep going to the search field.
    onPreviewOpenChanged: if (previewOpen) Qt.callLater(() => { if (previewLoader.item) previewLoader.item.forceActiveFocus() })
    onSettingsOpenChanged: if (settingsOpen) Qt.callLater(() => { if (settingsLoader.item) settingsLoader.item.forceActiveFocus() })

    function kindColor(k) {
        if (k === "url") return dark ? "#7cb7ff" : "#2563eb"
        if (k === "code") return dark ? "#6ee7b7" : "#059669"
        if (k === "color") return dark ? "#c4b5fd" : "#7c3aed"
        if (k === "path") return dark ? "#fcd34d" : "#b45309"
        return mut
    }
    readonly property var icons: ({
        text: '<path d="M4 6h16M4 12h10M4 18h13"/>',
        url: '<path d="M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1"/><path d="M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1"/>',
        code: '<path d="m8 8-4 4 4 4M16 8l4 4-4 4"/>',
        image: '<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="m21 16-5-5-9 9"/>',
        color: '<circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 0 0 0 16z" fill="CUR"/>',
        path: '<path d="M4 7a2 2 0 0 1 2-2h4l2 2h6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z"/>',
        pin: '<path d="M12 17v5M9 3h6l-1 6 4 4H6l4-4z" fill="CUR"/>',
        search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>',
        gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>'
    })
    function svg(name, c) {
        var col = "" + c
        var body = icons[name].replace(/CUR/g, col)
        return "data:image/svg+xml;utf8," + encodeURIComponent(
            '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="' + col +
            '" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">' + body + '</svg>')
    }

    function send(cmd) { control.setData(control.index(0, 0), JSON.stringify(cmd), 0x0100) }
    function act(op, extra) {
        var r = list.currentIndex
        if (r < 0) return
        var c = { op: op, row: r }
        for (var k in extra) c[k] = extra[k]
        send(c)
    }

    // Demo backdrop for screenshots on machines without a compositor.
    Rectangle {
        visible: appDemoBackdrop
        anchors.fill: parent
        gradient: Gradient {
            GradientStop { position: 0; color: dark ? "#1d2233" : "#cfd6e6" }
            GradientStop { position: 1; color: dark ? "#08080a" : "#eef0f5" }
        }
    }

    // ---------- the card, with layered shadow ----------
    Item {
        id: cardWrap
        anchors.fill: parent
        anchors.margins: pad
        scale: 1; opacity: 1
        Component.onCompleted: openAnim.start()
        ParallelAnimation {
            id: openAnim
            NumberAnimation { target: cardWrap; property: "opacity"; from: 0; to: 1; duration: 140 }
            SpringAnimation { target: cardWrap; property: "scale"; from: 0.96; to: 1; spring: 5; damping: 0.32; epsilon: 0.001 }
        }

        Rectangle {
            id: card
            anchors.fill: parent
            radius: 20
            gradient: Gradient {
                GradientStop { position: 0; color: dark ? "#17171c" : "#fbfbfc" }
                GradientStop { position: 1; color: dark ? "#111115" : "#f2f2f5" }
            }
            visible: false
        }
        MultiEffect {   // far, soft shadow
            source: card; anchors.fill: card
            shadowEnabled: true; shadowColor: Qt.rgba(0, 0, 0, dark ? .6 : .22)
            shadowBlur: 1.0; shadowVerticalOffset: 18; shadowScale: 0.98
            blurMax: 64
        }
        MultiEffect {   // near, tight shadow
            source: card; anchors.fill: card
            shadowEnabled: true; shadowColor: Qt.rgba(0, 0, 0, dark ? .35 : .08)
            shadowBlur: 0.25; shadowVerticalOffset: 2
        }
        Rectangle {     // hairline ring + top highlight
            anchors.fill: parent; radius: 20; color: "transparent"
            border.color: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.07); border.width: 1
            Rectangle { x: 20; width: parent.width - 40; y: 1; height: 1; color: hi }
        }

        // ---------- header ----------
        Column {
            id: top
            anchors { left: parent.left; right: parent.right; top: parent.top; margins: 14 }
            spacing: 10
            Row {
                width: parent.width; height: 30; spacing: 9
                Rectangle {
                    width: 18; height: 18; radius: 6; anchors.verticalCenter: parent.verticalCenter
                    gradient: Gradient {
                        GradientStop { position: 0; color: Qt.lighter(acc, 1.05) }
                        GradientStop { position: 1; color: Qt.darker(acc, 2.2) }
                    }
                    Rectangle { x: 4; width: 10; y: 1; height: 1; color: Qt.rgba(1,1,1,.35) }
                }
                Text { text: "Stashd"; color: fg; font { family: sans; pixelSize: 13; weight: Font.DemiBold } anchors.verticalCenter: parent.verticalCenter }
                Rectangle {
                    height: 18; width: cnt.implicitWidth + 14; radius: 9; color: s2; anchors.verticalCenter: parent.verticalCenter
                    Text { id: cnt; anchors.centerIn: parent; text: clipCount.toLocaleString(Qt.locale("en_US"), 'f', 0); color: mut; font { family: sans; pixelSize: 11; weight: Font.Medium } }
                }
                Item { width: parent.width - 18 - 9 * 4 - 60 - cnt.implicitWidth - 14 - 28; height: 1 }
                Rectangle {
                    width: 28; height: 28; radius: 8; anchors.verticalCenter: parent.verticalCenter
                    color: gearMa.containsMouse ? s2 : "transparent"
                    Image { anchors.centerIn: parent; width: 17; height: 17; sourceSize: Qt.size(34, 34); source: svg("gear", gearMa.containsMouse ? fg : mut) }
                    MouseArea { id: gearMa; anchors.fill: parent; hoverEnabled: true; onClicked: win.settingsOpen = true }
                }
            }
            // search
            Rectangle {
                width: parent.width; height: 42; radius: 12; color: s1
                border.color: line; border.width: 1
                Rectangle { anchors { left: parent.left; right: parent.right; top: parent.top; margins: 1 } height: 2; radius: 1; color: dark ? Qt.rgba(0,0,0,.25) : Qt.rgba(0,0,0,.04) }
                Image { id: sic; x: 12; anchors.verticalCenter: parent.verticalCenter; width: 17; height: 17; sourceSize: Qt.size(34, 34); source: svg("search", mut) }
                TextInput {
                    id: search
                    anchors { left: sic.right; leftMargin: 10; right: slash.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                    color: fg; selectionColor: acc; font { family: sans; pixelSize: 14 }
                    focus: true; clip: true
                    onTextChanged: send({ op: "filter", query: text })
                    Keys.forwardTo: [keys]
                    Text { visible: !search.text; text: "Search your stash…"; color: mut; font: search.font }
                }
                Kbd { id: slash; label: "/"; anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
            }
            // segmented kind filter
            Rectangle {
                id: seg
                width: parent.width; height: 32; radius: 11
                color: dark ? s1 : "#e9e9ee"; border.color: line; border.width: 1
                property var kinds: [["All", "all"], ["Pinned", "pinned"], ["Text", "text"], ["Links", "url"], ["Code", "code"], ["Images", "image"]]
                property int current: Math.max(0, kinds.findIndex(k => k[1] === (appKind || "all")))
                Rectangle {
                    id: ind
                    y: 3; height: parent.height - 6; radius: 8
                    width: (seg.width - 6) / seg.kinds.length
                    x: 3 + seg.current * width
                    color: dark ? s2 : "#ffffff"
                    border.color: dark ? Qt.rgba(1,1,1,.05) : Qt.rgba(0,0,0,.06); border.width: 1
                    Behavior on x { SpringAnimation { spring: 4; damping: 0.3; epsilon: 0.25 } }
                    Rectangle { x: 6; width: parent.width - 12; y: 1; height: 1; color: hi; visible: dark }
                }
                Row {
                    anchors.fill: parent; anchors.margins: 3
                    Repeater {
                        model: seg.kinds
                        Item {
                            width: (seg.width - 6) / seg.kinds.length; height: parent.height
                            Text {
                                anchors.centerIn: parent; text: modelData[0]
                                color: index === seg.current ? fg : mut
                                font { family: sans; pixelSize: 12; weight: Font.Medium }
                                Behavior on color { ColorAnimation { duration: 180 } }
                            }
                            MouseArea { anchors.fill: parent; onClicked: send({ op: "kind", kind: modelData[1] }) }
                        }
                    }
                }
            }
        }

        // ---------- preview (Space), slides over the list like Settings ----------
        Item { z: 9; anchors.fill: parent; id: previewWrap; clip: previewLayer.x > 0; visible: previewLayer.shownFrac > 0.001
        Rectangle {
            id: previewLayer
            width: parent.width; height: parent.height
            radius: 20
            color: dark ? "#141418" : "#f7f7f9"
            property real shownFrac: win.previewOpen ? 1 : 0
            Behavior on shownFrac { SpringAnimation { spring: 4.5; damping: 0.4; epsilon: 0.002 } }
            x: Math.round((1 - shownFrac) * width)
            border.color: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.07); border.width: 1
            clip: true
            Loader {
                id: previewLoader
                anchors.fill: parent; anchors.margins: 1
                active: win.previewOpen || previewWrap.visible
                onLoaded: if (win.previewOpen) item.forceActiveFocus()
                focus: win.previewOpen
                sourceComponent: Preview {
                    t: win
                    focus: true
                    onClose: { win.previewOpen = false; search.forceActiveFocus() }
                }
            }
        }
        }

        // ---------- settings page (slides over the list) ----------
        Item { z: 10; anchors.fill: parent; id: settingsWrap; clip: settingsLayer.x > 0; visible: settingsLayer.shownFrac > 0.001
        Rectangle {
            id: settingsLayer
            width: parent.width; height: parent.height
            radius: 20
            color: dark ? "#141418" : "#f7f7f9"
            // Animate a 0..1 progress, not x, so resizing the window never slides the page.
            property real shownFrac: win.settingsOpen ? 1 : 0
            Behavior on shownFrac { SpringAnimation { spring: 4.5; damping: 0.4; epsilon: 0.002 } }
            x: Math.round((1 - shownFrac) * width)
            border.color: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.07); border.width: 1
            clip: true
            Loader {
                id: settingsLoader
                anchors.fill: parent; anchors.margins: 1
                active: win.settingsOpen || settingsWrap.visible
                onLoaded: if (win.settingsOpen) item.forceActiveFocus()
                focus: win.settingsOpen
                sourceComponent: Settings {
                    t: win
                    focus: true
                    onClose: { win.settingsOpen = false; search.forceActiveFocus() }
                }
            }
        }
        }

        // ---------- list ----------
        ListView {
            id: list
            anchors { left: parent.left; right: parent.right; top: top.bottom; bottom: foot.top; leftMargin: 8; rightMargin: 8; topMargin: 2 }
            clip: true
            model: clips
            currentIndex: 0
            boundsBehavior: Flickable.StopAtBounds
            highlightMoveDuration: 0
            bottomMargin: 10
            section.property: "group"
            section.delegate: Item {
                width: list.width; height: 34
                Text { x: 10; y: 14; text: section.toUpperCase(); color: mut; font { family: sans; pixelSize: 11; weight: Font.DemiBold; letterSpacing: 0.7 } }
                Text { anchors.right: parent.right; anchors.rightMargin: 10; y: 14; text: groupCounts[section] || ""; color: mut; opacity: .7; font { family: sans; pixelSize: 11; weight: Font.Medium } }
            }
            delegate: Item {
                id: rowItem
                width: list.width; height: 54
                property bool sel: ListView.isCurrentItem
                Rectangle {   // selected row lifts: raised surface + accent edge + neutral shadow
                    id: bg
                    anchors.fill: parent; radius: 13
                    color: rowItem.sel ? (dark ? s1 : "#ffffff") : (ma.containsMouse ? Qt.rgba(dark ? 1 : 0, dark ? 1 : 0, dark ? 1 : 0, .025) : "transparent")
                    border.width: rowItem.sel ? (dark ? 1 : 1.5) : 0
                    border.color: Qt.rgba(acc.r, acc.g, acc.b, dark ? .55 : 1)
                    Behavior on color { ColorAnimation { duration: 120 } }
                    Rectangle { visible: rowItem.sel && dark; x: 13; width: parent.width - 26; y: 1; height: 1; color: hi }
                    layer.enabled: rowItem.sel
                    layer.effect: MultiEffect {
                        shadowEnabled: true; shadowColor: Qt.rgba(0, 0, 0, dark ? .35 : .08)
                        shadowBlur: 0.35; shadowVerticalOffset: 2
                    }
                }
                // leading tile or thumbnail
                Item {
                    id: lead
                    x: 10; width: 34; height: 34; anchors.verticalCenter: parent.verticalCenter
                    Rectangle {
                        visible: kind !== "image"
                        anchors.fill: parent; radius: 10; color: dark ? s2 : "#ffffff"
                        border.color: dark ? "transparent" : Qt.rgba(0,0,0,.06); border.width: dark ? 0 : 1
                        Rectangle { visible: dark; x: 8; width: 18; y: 1; height: 1; color: hi }
                        Image { anchors.centerIn: parent; width: 16; height: 16; sourceSize: Qt.size(32, 32); source: svg(kind in icons ? kind : "text", kindColor(kind)) }
                    }
                    Image {
                        id: thumb
                        visible: kind === "image"
                        anchors.fill: parent; source: kind === "image" ? imageUrl : ""; fillMode: Image.PreserveAspectCrop
                        sourceSize: Qt.size(68, 68)
                        layer.enabled: kind === "image"
                        layer.effect: MultiEffect {
                            maskEnabled: true; maskSource: thumbMask
                            maskThresholdMin: 0.5; maskSpreadAtMin: 1.0
                        }
                    }
                    Item {
                        id: thumbMask; anchors.fill: parent; visible: false; layer.enabled: true; layer.smooth: true
                        Rectangle { anchors.fill: parent; radius: 10; color: "black" }
                    }
                    Rectangle {   // hairline ring over the thumbnail
                        visible: kind === "image"; anchors.fill: parent; radius: 10; color: "transparent"
                        border.color: Qt.rgba(1, 1, 1, dark ? .1 : .0); border.width: 1
                    }
                }
                Column {
                    anchors { left: lead.right; leftMargin: 12; right: pinIc.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                    spacing: 2
                    Item {
                        width: parent.width; height: 19
                        Rectangle {
                            id: sw; visible: kind === "color"; width: 12; height: 12; radius: 4; y: 4
                            color: kind === "color" ? value : "transparent"; border.color: Qt.rgba(1,1,1,.25); border.width: 1
                        }
                        Text {
                            anchors { left: sw.visible ? sw.right : parent.left; leftMargin: sw.visible ? 7 : 0; right: parent.right }
                            text: title
                            elide: Text.ElideRight
                            horizontalAlignment: rtl ? Text.AlignRight : Text.AlignLeft
                            textFormat: Text.PlainText
                            color: fg
                            font.family: rtl ? arabic : ((kind === "code" || kind === "path" || kind === "color") ? mono : sans)
                            font.pixelSize: (kind === "code" || kind === "path" || kind === "color") ? 12 : 14
                        }
                    }
                    Text { width: parent.width; text: meta; color: mut; elide: Text.ElideRight; font { family: sans; pixelSize: 12 } }
                }
                Image {
                    id: pinIc
                    visible: pinned
                    anchors { right: num.left; rightMargin: pinned ? 8 : 0; verticalCenter: parent.verticalCenter }
                    width: pinned ? 14 : 0; height: 14; sourceSize: Qt.size(28, 28); source: svg("pin", acc)
                }
                Kbd {
                    id: num
                    anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter }
                    label: number > 0 ? number : ""
                    lit: rowItem.sel
                    opacity: number > 0 ? 1 : 0
                }
                MouseArea {
                    id: ma; anchors.fill: parent; hoverEnabled: true
                    onEntered: if (appHoverSelect) list.currentIndex = index
                    onClicked: { list.currentIndex = index; act("paste", {}) }
                }
            }
            Text {
                anchors.centerIn: parent; visible: list.count === 0
                text: search.text ? "Nothing matches “" + search.text + "”" : "Copy something and it shows up here"
                color: mut; font { family: sans; pixelSize: 13 }
            }
        }

        // ---------- footer ----------
        Rectangle {
            id: foot
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            height: 42; color: "transparent"
            Rectangle { width: parent.width; height: 1; color: line }
            Row {
                anchors.centerIn: parent
                spacing: 18
                Repeater {
                    id: hints
                    model: [["1–9", "paste"], ["Space", "preview"], ["Tab", "pins"], ["^P", "pin"]]
                    Row {
                        spacing: 5; anchors.verticalCenter: parent.verticalCenter
                        Kbd { label: modelData[0]; small: true }
                        Text { text: modelData[1]; color: mut; font { family: sans; pixelSize: 12 } anchors.verticalCenter: parent.verticalCenter }
                    }
                }
            }
        }
    }

    // ---------- keyboard ----------
    Item {
        id: keys
        Keys.onPressed: (e) => {
            var mod = e.modifiers
            if (e.key === Qt.Key_Down || (e.key === Qt.Key_J && mod & Qt.ControlModifier) || (e.key === Qt.Key_N && mod & Qt.ControlModifier)) {
                list.incrementCurrentIndex(); e.accepted = true
            } else if (e.key === Qt.Key_Up || (e.key === Qt.Key_K && mod & Qt.ControlModifier) || false) {
                list.decrementCurrentIndex(); e.accepted = true
            } else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) {
                act(mod & Qt.ShiftModifier ? "pastePlain" : "paste", {}); e.accepted = true
            } else if (e.key === Qt.Key_Space && (search.text === "" || mod & Qt.ShiftModifier)) {   // clipse-gui: Space previews
                act("preview", {}); win.previewOpen = true; e.accepted = true
            } else if (e.key === Qt.Key_Tab) {   // clipse-gui: Tab shows only pinned clips
                send({ op: "kind", kind: appKind === "pinned" ? "all" : "pinned" }); e.accepted = true
            } else if (e.key === Qt.Key_P && mod & Qt.ControlModifier) {
                act("pin", {}); e.accepted = true
            } else if (e.key === Qt.Key_Delete) {
                act("delete", {}); e.accepted = true
            } else if (e.key === Qt.Key_Escape) {
                if (search.text) search.text = ""; else send({ op: "close" })
                e.accepted = true
            } else if (e.key >= Qt.Key_1 && e.key <= Qt.Key_9 && (mod & Qt.AltModifier || search.text === "")) {
                var n = e.key - Qt.Key_1
                if (n < list.count) { list.currentIndex = n; act("paste", {}) }
                e.accepted = true
            } else if (e.key === Qt.Key_Slash && search.text === "") {
                e.accepted = true
            }
        }
    }

    // --screenshot PATH: render, save the window (with alpha) and exit.
    Timer {
        running: appScreenshot !== "" && win.visible; interval: 1200
        onTriggered: win.contentItem.grabToImage(function (r) { r.saveToFile(appScreenshot); send({ op: "shotDone" }) })
    }

    // Resident mode: Go shows/hides this window; reset and replay the open spring.
    onVisibleChanged: if (visible) { search.text = ""; list.currentIndex = 0; search.forceActiveFocus(); openAnim.restart() }
    property bool reportFrame: false
    onFrameSwapped: if (reportFrame) { reportFrame = false; send({ op: "shown" }) }

    // Lets Go push simple state into QML.
    Connections {
        target: clips
        function onModelReset() { if (list.currentIndex < 0 || list.currentIndex >= list.count) list.currentIndex = 0 }
    }
}
