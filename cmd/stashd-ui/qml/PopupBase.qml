import QtQuick
import QtQuick.Window
import "Highlight.js" as Hl

// Cursor popup, hosted by PopupLayer.qml (full-output overlay, click outside
// closes) or PopupPlain.qml (just the card, closes on focus loss).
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

    Theme { id: theme; s2: dark ? "#2c2c35" : "#eeeef2" }
    readonly property color glass: theme.dark ? Qt.rgba(28/255, 28/255, 34/255, appDemoBackdrop ? .96 : .95) : Qt.rgba(1, 1, 1, .97)
    readonly property color card: theme.ownPage ? Qt.alpha(theme.page, glass.a) : glass

    function handleKey(e) {
        var ctl = e.modifiers & (Qt.ControlModifier | Qt.MetaModifier)
        if (e.key === Qt.Key_Down || (e.key === Qt.Key_J && ctl)) plist.incrementCurrentIndex()
        else if (e.key === Qt.Key_Up || (e.key === Qt.Key_K && ctl)) plist.decrementCurrentIndex()
        else if (e.key === Qt.Key_F && ctl) { filter.forceActiveFocus(); filter.selectAll() }
        else if (e.key === Qt.Key_Tab) theme.send({ op: "kind", kind: appKind === "pinned" ? "all" : "pinned" })
        else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) theme.send({ op: e.modifiers & Qt.ShiftModifier ? "pastePlain" : "paste", row: plist.currentIndex })
        else if (e.key === Qt.Key_Escape) { if (filter.text && appClearSearchOnEsc) filter.text = ""; else theme.send({ op: "close" }) }
        else if (e.key >= Qt.Key_1 && e.key <= Qt.Key_9 && (filter.text === "" || e.modifiers & Qt.AltModifier)) {
            var n = e.key - Qt.Key_1
            if (n < plist.count) theme.send({ op: "paste", row: n })
        }
        else if (!Hl.typeInto(filter, e)) return
        e.accepted = true
    }

    // Called by Go right after show(): reset and spring open.
    function opened() {
        filter.text = ""
        plist.currentIndex = 0
        keys.forceActiveFocus()
        openAnim.restart()
    }
    onVisibleChanged: if (visible) opened()
    property int openSerial: 0          // Go bumps this when asked to open while already open
    onOpenSerialChanged: opened()
    onActiveChanged: if (!active && visible && !popFull) theme.send({ op: "close" })
    property bool reportFrame: false
    onFrameSwapped: if (reportFrame) { reportFrame = false; theme.send({ op: "shown" }) }

    // Demo backdrop + fake cursor for screenshots without a compositor.
    Rectangle {
        visible: appDemoBackdrop && popFull
        anchors.fill: parent
        gradient: Gradient {
            GradientStop { position: 0; color: theme.dark ? "#1a1e2b" : "#cfd6e6" }
            GradientStop { position: 1; color: theme.dark ? "#0d0e12" : "#eef0f5" }
        }
    }

    // Click anywhere outside the card to close.
    MouseArea { anchors.fill: parent; enabled: popFull; onClicked: theme.send({ op: "close" }) }

    Item {
        id: cardWrap
        x: popFull ? popX : shadowPad
        y: popFull ? popY : shadowPad + (popBelow ? 8 : 0)
        width: cardW; height: cardH
        transformOrigin: popNotchX >= 0 ? (popBelow ? Item.Top : Item.Bottom) : Item.Center
        ParallelAnimation {
            id: openAnim
            NumberAnimation { target: cardWrap; property: "opacity"; from: 0; to: 1; duration: 110; easing.type: Easing.OutQuad }
            NumberAnimation { target: cardWrap; property: "yOff"; from: popBelow ? -8 : 8; to: 0; duration: 150; easing.type: Easing.OutCubic }
        }
        property real yOff: 0
        transform: Translate { y: cardWrap.yOff }
        MouseArea { anchors.fill: parent }   // swallow clicks on the card itself
        Item { id: keys; focus: true; Keys.onPressed: (e) => pw.handleKey(e) }

        Repeater {   // soft shadow from stacked translucent rounded rects: static, no shader
            model: appCompositorDecorations ? 0 : 11
            Rectangle {
                readonly property int g: (index + 1) * 2
                x: -g; y: 4 - g; width: cardW + g * 2; height: cardH + g * 2
                radius: 16 + g
                color: Qt.rgba(0, 0, 0, theme.dark ? .05 : .02)
            }
        }
        Rectangle { anchors.fill: parent; radius: 16; color: card }
        // notch, rotated square sharing the card colour
        Rectangle {
            visible: popNotchX >= 0
            width: 12; height: 12; radius: 3; rotation: 45
            color: card
            x: popNotchX - 6
            y: popBelow ? -6 : parent.height - 6
            border.color: theme.dark ? Qt.rgba(1,1,1,.09) : Qt.rgba(0,0,0,.08); border.width: 1
            Rectangle {   // hide the inner half of the border
                color: card
                width: 12; height: 12; rotation: 0
                x: popBelow ? 2 : -2; y: popBelow ? 2 : -2
            }
        }
        Rectangle {
            anchors.fill: parent; radius: 16; color: "transparent"
            border.color: theme.dark ? Qt.rgba(1,1,1,.09) : Qt.rgba(0,0,0,.08); border.width: 1
        }

        // filter line
        Item {
            id: head
            x: 6; y: 6; width: parent.width - 12; height: 34
            Image { id: sic; x: 10; anchors.verticalCenter: parent.verticalCenter; width: 15; height: 15; sourceSize: Qt.size(30, 30); source: theme.svg("search", theme.mut) }
            TextInput {
                id: filter
                anchors { left: sic.right; leftMargin: 8; right: pinChip.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                color: theme.fg; selectionColor: theme.acc; selectedTextColor: theme.accInk; font { family: theme.sans; pixelSize: 13 }
                clip: true
                onTextChanged: theme.send({ op: "filter", query: text })
                Keys.onPressed: (e) => pw.handleKey(e)
                Text { visible: !filter.text; text: appKind === "pinned" ? "Filter pinned clips" : "Type to filter"; color: theme.mut; font: filter.font }
            }
            // Tab toggles "pinned only"; this chip shows the state and toggles on click
            Rectangle {
                id: pinChip
                anchors { right: parent.right; rightMargin: 6; verticalCenter: parent.verticalCenter }
                height: 22; radius: 7
                width: pinRow.width + 14
                readonly property bool on: appKind === "pinned"
                color: on ? (theme.dark ? Qt.rgba(1,1,1,.10) : Qt.rgba(0,0,0,.07)) : "transparent"
                border.color: on ? Qt.rgba(theme.acc.r, theme.acc.g, theme.acc.b, .55) : (theme.dark ? Qt.rgba(1,1,1,.08) : Qt.rgba(0,0,0,.08)); border.width: 1
                Row {
                    id: pinRow; anchors.centerIn: parent; spacing: 5
                    Image { width: 11; height: 11; anchors.verticalCenter: parent.verticalCenter; sourceSize: Qt.size(22, 22); source: theme.svg("pin", pinChip.on ? theme.acc : theme.mut) }
                    Text { text: pinChip.on ? "Pinned" : "Tab"; color: pinChip.on ? theme.fg : theme.mut; font { family: theme.sans; pixelSize: 11; weight: Font.Medium } }
                }
                MouseArea { anchors.fill: parent; onClicked: theme.send({ op: "kind", kind: pinChip.on ? "all" : "pinned" }) }
            }
            Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: theme.dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.06) }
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
                    color: sel ? (theme.dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.045)) : "transparent"
                    border.width: sel ? 1 : 0
                    border.color: Qt.rgba(theme.acc.r, theme.acc.g, theme.acc.b, .5)
                }
                KindTile {
                    id: tile
                    x: 8; width: 26; height: 26; radius: 8; anchors.verticalCenter: parent.verticalCenter
                    th: theme; kind: model.kind; value: model.value; iconPx: 14
                    color: theme.tinted ? theme.alt : theme.s2; visible: kind !== "image"
                }
                Image {
                    visible: kind === "image"
                    x: 8; width: 26; height: 26; anchors.verticalCenter: parent.verticalCenter
                    source: kind === "image" ? imageUrl : ""; sourceSize: Qt.size(52, 52); fillMode: Image.PreserveAspectCrop
                }
                ClipTitle {
                    anchors { left: tile.right; leftMargin: 10; right: k.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
                    th: theme; kind: model.kind; title: model.title; rtl: model.rtl; query: filter.text; px: 13
                }
                Kbd { id: k; anchors { right: parent.right; rightMargin: 8; verticalCenter: parent.verticalCenter } label: number > 0 ? number : ""; lit: sel; opacity: number > 0 ? 1 : 0 }
                MouseArea {
                    anchors.fill: parent; hoverEnabled: true
                    onEntered: if (appHoverSelect) plist.currentIndex = index
                    onClicked: (m) => {
                        if (kind === "url" && m.modifiers & Qt.ControlModifier && appOpenLinks) theme.send({ op: "openUrl", row: index })
                        else theme.send({ op: "paste", row: index })
                    }
                }
            }
        }
        Text {
            visible: plist.count === 0
            anchors.centerIn: plist
            text: filter.text ? "No matches" : "Nothing copied yet"
            color: theme.mut; font { family: theme.sans; pixelSize: 12 }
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
        onTriggered: pw.contentItem.grabToImage(function (r) { r.saveToFile(appScreenshot); theme.send({ op: "shotDone" }) })
    }
}
