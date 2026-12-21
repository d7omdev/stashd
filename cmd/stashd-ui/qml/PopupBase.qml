import QtQuick
import QtQuick.Window
import QtQuick.Effects

// Cursor popup. Two ways to host it (chosen by Go):
//  - layer-shell (PopupLayer.qml): this Window covers the whole output, is
//    transparent, and any click outside the card closes it.
//  - plain (PopupPlain.qml): the Window is just the card, placed by Go, and
//    closes when it loses focus.
// Go sets: popX, popY (card position in the window), popNotchX (-1 = none),
// popBelow (notch on top edge), popFull (window covers the output).
Window {
    id: pw
    visible: false
    color: "transparent"
    flags: Qt.FramelessWindowHint | Qt.WindowStaysOnTopHint | (popFull ? Qt.Window : Qt.Tool)
    title: "Stashd popup"
    property bool popFull: false

    readonly property int cardW: 316
    readonly property int rowH: 38
    readonly property int maxRows: 7
    readonly property int shown: Math.min(Math.max(plist.count, 1), maxRows)
    readonly property int cardH: 6 + 34 + 5 + shown * rowH + 6
    readonly property int shadowPad: 26

    width: popFull ? Screen.width : cardW + shadowPad * 2
    height: popFull ? Screen.height : cardH + shadowPad * 2 + 8

    // theme (same names as Main.qml so Kbd.qml works)
    property bool dark: appTheme === "system" ? Qt.styleHints.colorScheme !== Qt.ColorScheme.Light : appTheme !== "light"
    property color acc: appAccent
    readonly property color s1: dark ? "#26262e" : "#ffffff"
    readonly property color s2: dark ? "#2c2c35" : "#eeeef2"
    readonly property color fg: dark ? "#ececf2" : "#17171c"
    readonly property color mut: dark ? "#8b8b98" : "#55555f"
    readonly property color hi: dark ? Qt.rgba(1,1,1,.08) : Qt.rgba(1,1,1,.9)
    readonly property color glass: dark ? Qt.rgba(28/255, 28/255, 34/255, appDemoBackdrop ? .94 : .80) : Qt.rgba(1, 1, 1, .86)

    function send(cmd) { control.setData(control.index(0, 0), JSON.stringify(cmd), 0x0100) }
    function kindColor(k) {
        if (k === "url") return dark ? "#7cb7ff" : "#2563eb"
        if (k === "code") return dark ? "#6ee7b7" : "#059669"
        if (k === "color") return dark ? "#c4b5fd" : "#7c3aed"
        if (k === "path") return dark ? "#fcd34d" : "#b45309"
        return mut
    }
    function svg(name, c) {
        var icons = {
            text: '<path d="M4 6h16M4 12h10M4 18h13"/>',
            url: '<path d="M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1"/><path d="M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1"/>',
            code: '<path d="m8 8-4 4 4 4M16 8l4 4-4 4"/>',
            image: '<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="m21 16-5-5-9 9"/>',
            color: '<circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 0 0 0 16z" fill="CUR"/>',
            path: '<path d="M4 7a2 2 0 0 1 2-2h4l2 2h6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z"/>',
            search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>'
        }
        var col = "" + c
        return "data:image/svg+xml;utf8," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="' + col +
            '" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">' + (icons[name] || icons.text).replace(/CUR/g, col) + '</svg>')
    }

    // Called by Go right after show(): reset and spring open.
    function opened() {
        filter.text = ""
        plist.currentIndex = 0
        filter.forceActiveFocus()
        openAnim.restart()
    }
    onVisibleChanged: if (visible) opened()
    property int openSerial: 0          // Go bumps this when asked to open while already open
    onOpenSerialChanged: opened()
    onActiveChanged: if (!active && visible && !popFull) send({ op: "close" })
    property bool reportFrame: false
    onFrameSwapped: if (reportFrame) { reportFrame = false; send({ op: "shown" }) }

    // Demo backdrop + fake cursor for screenshots without a compositor.
    Rectangle {
        visible: appDemoBackdrop && popFull
        anchors.fill: parent
        gradient: Gradient {
            GradientStop { position: 0; color: dark ? "#1a1e2b" : "#cfd6e6" }
            GradientStop { position: 1; color: dark ? "#0d0e12" : "#eef0f5" }
        }
    }

    // Click anywhere outside the card to close.
    MouseArea { anchors.fill: parent; enabled: popFull; onClicked: send({ op: "close" }) }

    Item {
        id: cardWrap
        x: popFull ? popX : shadowPad
        y: popFull ? popY : shadowPad + (popBelow ? 8 : 0)
        width: cardW; height: cardH
        transformOrigin: popNotchX >= 0 ? (popBelow ? Item.Top : Item.Bottom) : Item.Center
        ParallelAnimation {
            id: openAnim
            NumberAnimation { target: cardWrap; property: "opacity"; from: 0; to: 1; duration: 120 }
            SpringAnimation { target: cardWrap; property: "scale"; from: 0.86; to: 1; spring: 6; damping: 0.36; epsilon: 0.002 }
            NumberAnimation { target: cardWrap; property: "yOff"; from: popBelow ? -6 : 6; to: 0; duration: 260; easing.type: Easing.OutBack }
        }
        property real yOff: 0
        transform: Translate { y: cardWrap.yOff }
        MouseArea { anchors.fill: parent }   // swallow clicks on the card itself

        Rectangle {
            id: glassCard
            anchors.fill: parent; radius: 16; color: glass
            visible: false
        }
        MultiEffect {
            source: glassCard; anchors.fill: glassCard
            shadowEnabled: true; shadowColor: Qt.rgba(0, 0, 0, dark ? .55 : .22)
            shadowBlur: 1.0; shadowVerticalOffset: 14; blurMax: 48
        }
        MultiEffect {
            source: glassCard; anchors.fill: glassCard
            shadowEnabled: true; shadowColor: Qt.rgba(0, 0, 0, dark ? .4 : .1)
            shadowBlur: 0.3; shadowVerticalOffset: 3
        }
        // notch, rotated square sharing the card colour
        Rectangle {
            visible: popNotchX >= 0
            width: 12; height: 12; radius: 3; rotation: 45
            color: glass
            x: popNotchX - 6
            y: popBelow ? -6 : parent.height - 6
            border.color: dark ? Qt.rgba(1,1,1,.09) : Qt.rgba(0,0,0,.08); border.width: 1
            Rectangle {   // hide the inner half of the border
                color: glass
                width: 12; height: 12; rotation: 0
                x: popBelow ? 2 : -2; y: popBelow ? 2 : -2
            }
        }
        Rectangle {
            anchors.fill: parent; radius: 16; color: "transparent"
            border.color: dark ? Qt.rgba(1,1,1,.09) : Qt.rgba(0,0,0,.08); border.width: 1
            Rectangle { x: 16; width: parent.width - 32; y: 1; height: 1; color: hi }
        }

        // filter line
        Item {
            id: head
            x: 6; y: 6; width: parent.width - 12; height: 34
            Image { id: sic; x: 10; anchors.verticalCenter: parent.verticalCenter; width: 15; height: 15; sourceSize: Qt.size(30, 30); source: svg("search", mut) }
            TextInput {
                id: filter
                anchors { left: sic.right; leftMargin: 8; right: pinChip.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                color: fg; selectionColor: acc; font { family: "Inter"; pixelSize: 13 }
                clip: true
                onTextChanged: send({ op: "filter", query: text })
                Keys.onPressed: (e) => {
                    if (e.key === Qt.Key_Down || (e.key === Qt.Key_J && e.modifiers & Qt.ControlModifier) ) { plist.incrementCurrentIndex(); e.accepted = true }
                    else if (e.key === Qt.Key_Tab) { send({ op: "kind", kind: appKind === "pinned" ? "all" : "pinned" }); e.accepted = true }
                    else if (e.key === Qt.Key_Up || (e.key === Qt.Key_K && e.modifiers & Qt.ControlModifier) ) { plist.decrementCurrentIndex(); e.accepted = true }
                    else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) { send({ op: e.modifiers & Qt.ShiftModifier ? "pastePlain" : "paste", row: plist.currentIndex }); e.accepted = true }
                    else if (e.key === Qt.Key_Escape) { if (filter.text) filter.text = ""; else send({ op: "close" }); e.accepted = true }
                    else if (e.key >= Qt.Key_1 && e.key <= Qt.Key_9 && (filter.text === "" || e.modifiers & Qt.AltModifier)) {
                        var n = e.key - Qt.Key_1
                        if (n < plist.count) send({ op: "paste", row: n })
                        e.accepted = true
                    }
                }
                Text { visible: !filter.text; text: appKind === "pinned" ? "Filter pinned clips" : "Type to filter"; color: mut; font: filter.font }
            }
            // Tab toggles "pinned only"; this chip shows the state and toggles on click
            Rectangle {
                id: pinChip
                anchors { right: parent.right; rightMargin: 6; verticalCenter: parent.verticalCenter }
                height: 22; radius: 7
                width: pinRow.width + 14
                readonly property bool on: appKind === "pinned"
                color: on ? (dark ? Qt.rgba(1,1,1,.10) : Qt.rgba(0,0,0,.07)) : "transparent"
                border.color: on ? Qt.rgba(acc.r, acc.g, acc.b, .55) : (dark ? Qt.rgba(1,1,1,.08) : Qt.rgba(0,0,0,.08)); border.width: 1
                Row {
                    id: pinRow; anchors.centerIn: parent; spacing: 5
                    Image { width: 11; height: 11; anchors.verticalCenter: parent.verticalCenter; sourceSize: Qt.size(22, 22); source: svg("pin", pinChip.on ? acc : mut) }
                    Text { text: pinChip.on ? "Pinned" : "Tab"; color: pinChip.on ? fg : mut; font { family: "Inter"; pixelSize: 11; weight: Font.Medium } }
                }
                MouseArea { anchors.fill: parent; onClicked: send({ op: "kind", kind: pinChip.on ? "all" : "pinned" }) }
            }
            Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.06) }
        }

        ListView {
            id: plist
            x: 6; y: head.y + head.height + 5
            width: parent.width - 12; height: shown * rowH
            model: clips
            clip: true; interactive: count > maxRows
            highlightMoveDuration: 0
            delegate: Item {
                width: plist.width; height: rowH
                property bool sel: ListView.isCurrentItem
                Rectangle {
                    anchors.fill: parent; radius: 10
                    color: sel ? (dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.045)) : "transparent"
                    border.width: sel ? 1 : 0
                    border.color: Qt.rgba(acc.r, acc.g, acc.b, .5)
                }
                Rectangle {
                    id: tile
                    x: 8; width: 26; height: 26; radius: 8; anchors.verticalCenter: parent.verticalCenter
                    color: s2; visible: kind !== "image"
                    Image { anchors.centerIn: parent; width: 14; height: 14; sourceSize: Qt.size(28, 28); source: svg(kind, kindColor(kind)) }
                }
                Image {
                    visible: kind === "image"
                    x: 8; width: 26; height: 26; anchors.verticalCenter: parent.verticalCenter
                    source: kind === "image" ? imageUrl : ""; sourceSize: Qt.size(52, 52); fillMode: Image.PreserveAspectCrop
                }
                Rectangle {
                    id: sw; visible: kind === "color"; width: 11; height: 11; radius: 3
                    anchors { left: tile.right; leftMargin: 10; verticalCenter: parent.verticalCenter }
                    color: kind === "color" ? value : "transparent"; border.color: Qt.rgba(1,1,1,.25); border.width: 1
                }
                Text {
                    anchors { left: sw.visible ? sw.right : tile.right; leftMargin: sw.visible ? 6 : 10; right: k.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                    text: title; color: fg; elide: Text.ElideRight; textFormat: Text.PlainText
                    horizontalAlignment: rtl ? Text.AlignRight : Text.AlignLeft
                    font.family: rtl ? "Noto Sans Arabic" : ((kind === "code" || kind === "path" || kind === "color") ? "JetBrains Mono" : "Inter")
                    font.pixelSize: (kind === "code" || kind === "path" || kind === "color") ? 12 : 13
                }
                Kbd { id: k; anchors { right: parent.right; rightMargin: 8; verticalCenter: parent.verticalCenter } label: number > 0 ? number : ""; lit: sel; opacity: number > 0 ? 1 : 0 }
                MouseArea {
                    anchors.fill: parent; hoverEnabled: true
                    onEntered: plist.currentIndex = index
                    onClicked: send({ op: "paste", row: index })
                }
            }
        }
        Text {
            visible: plist.count === 0
            anchors.centerIn: plist
            text: filter.text ? "No matches" : "Nothing copied yet"
            color: mut; font { family: "Inter"; pixelSize: 12 }
        }
    }

    // Fake pointer for demo screenshots.
    Image {
        visible: appDemoBackdrop && popFull && popNotchX >= 0
        x: popX + popNotchX - 1; y: popBelow ? popY - 14 - 1 : popY + cardH + 14 - 20
        width: 20; height: 20; sourceSize: Qt.size(40, 40)
        source: "data:image/svg+xml;utf8," + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="m4 4 7 17 2.5-7.5L21 11z" fill="white" stroke="black" stroke-width="1.5" stroke-linejoin="round"/></svg>')
    }

    Timer {
        running: appScreenshot !== "" && pw.visible; interval: 900
        onTriggered: pw.contentItem.grabToImage(function (r) { r.saveToFile(appScreenshot); send({ op: "shotDone" }) })
    }
}
