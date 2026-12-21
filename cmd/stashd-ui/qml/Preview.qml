import QtQuick

// Full preview of one clip, over the list. Data: appPreviewJson from Go.
// Keys (same as clipse-gui): Space/Esc close, Enter paste, Ctrl+F find,
// Ctrl+B format JSON, Ctrl+C copy selection (or everything), Ctrl +/-/0 zoom.
Item {
    id: pv
    required property var t
    property var d: appPreviewJson ? JSON.parse(appPreviewJson) : ({})
    property real zoom: 1.0
    property string flash: ""
    signal close()

    readonly property bool isImage: d.kind === "image"
    readonly property bool isMono: d.kind === "code" || d.kind === "path" || d.kind === "color"

    function say(msg) { flash = msg; flashTimer.restart() }
    Timer { id: flashTimer; interval: 1400; onTriggered: pv.flash = "" }

    function findNext(back) {
        var q = findInput.text
        if (!q) return
        var hay = body.text.toLowerCase(), needle = q.toLowerCase()
        var from = back ? body.selectionStart - 1 : body.selectionEnd
        var i = back ? hay.lastIndexOf(needle, Math.max(0, from)) : hay.indexOf(needle, from)
        if (i < 0) i = back ? hay.lastIndexOf(needle) : hay.indexOf(needle)   // wrap
        if (i < 0) { say("No match"); return }
        body.select(i, i + q.length)
        var r = body.positionToRectangle(i)
        flick.contentY = Math.max(0, Math.min(r.y - flick.height / 3, flick.contentHeight - flick.height))
    }

    focus: true
    Keys.onPressed: (e) => {
        var ctrl = e.modifiers & Qt.ControlModifier
        if (e.key === Qt.Key_Escape) {
            if (findBar.visible) { findBar.visible = false; pv.forceActiveFocus() } else pv.close()
            e.accepted = true
        } else if (e.key === Qt.Key_Space && !findInput.activeFocus) {
            pv.close(); e.accepted = true
        } else if ((e.key === Qt.Key_Return || e.key === Qt.Key_Enter) && !findInput.activeFocus) {
            t.send({ op: e.modifiers & Qt.ShiftModifier ? "pastePlain" : "paste", row: d.row }); e.accepted = true
        } else if (ctrl && e.key === Qt.Key_F && !isImage) {
            findBar.visible = true; findInput.forceActiveFocus(); findInput.selectAll(); e.accepted = true
        } else if (ctrl && e.key === Qt.Key_B && !isImage) {
            t.send({ op: "previewFormat" }); e.accepted = true
        } else if (ctrl && e.key === Qt.Key_C && !isImage) {
            var sel = body.selectedText
            t.send({ op: "copyText", query: sel || body.text })
            say(sel ? "Selection copied" : "All text copied"); e.accepted = true
        } else if (ctrl && (e.key === Qt.Key_Plus || e.key === Qt.Key_Equal)) {
            zoom = Math.min(3, zoom + 0.1); e.accepted = true
        } else if (ctrl && e.key === Qt.Key_Minus) {
            zoom = Math.max(0.6, zoom - 0.1); e.accepted = true
        } else if (ctrl && e.key === Qt.Key_0) {
            zoom = 1.0; e.accepted = true
        } else if (e.key === Qt.Key_Down) { flick.contentY = Math.min(flick.contentY + 40, Math.max(0, flick.contentHeight - flick.height)); e.accepted = true }
        else if (e.key === Qt.Key_Up) { flick.contentY = Math.max(0, flick.contentY - 40); e.accepted = true }
    }
    Connections {   // "Text formatted" / "No formatting applied" from Go
        target: pv
        function onDChanged() { if (pv.d.flash) pv.say(pv.d.flash) }
    }

    // header
    Item {
        id: head
        anchors { left: parent.left; right: parent.right; top: parent.top }
        height: 52
        Rectangle {
            id: back
            x: 10; width: 30; height: 30; radius: 9; anchors.verticalCenter: parent.verticalCenter
            color: backMa.containsMouse ? t.s2 : "transparent"
            Text { anchors.centerIn: parent; text: "‹"; color: t.fg; font { family: t.sans; pixelSize: 22 } }
            MouseArea { id: backMa; anchors.fill: parent; hoverEnabled: true; onClicked: pv.close() }
        }
        Column {
            anchors { left: back.right; leftMargin: 8; right: pasteBtn.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
            spacing: 1
            Text { width: parent.width; text: d.heading || ""; color: t.fg; elide: Text.ElideRight; font { family: t.sans; pixelSize: 13; weight: Font.DemiBold } }
            Text { width: parent.width; text: d.meta || ""; color: t.mut; elide: Text.ElideRight; font { family: t.sans; pixelSize: 11 } }
        }
        Rectangle {
            id: pasteBtn
            anchors { right: parent.right; rightMargin: 12; verticalCenter: parent.verticalCenter }
            height: 28; width: pasteRow.width + 18; radius: 8
            color: pasteMa.containsMouse ? t.s2 : t.s1
            border.color: t.line; border.width: 1
            Row {
                id: pasteRow; anchors.centerIn: parent; spacing: 6
                Text { text: "Paste"; color: t.fg; anchors.verticalCenter: parent.verticalCenter; font { family: t.sans; pixelSize: 12; weight: Font.Medium } }
                Kbd { label: "↵"; small: true; anchors.verticalCenter: parent.verticalCenter }
            }
            MouseArea { id: pasteMa; anchors.fill: parent; hoverEnabled: true; onClicked: t.send({ op: "paste", row: d.row }) }
        }
        Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: t.line }
    }

    // find bar (Ctrl+F)
    Rectangle {
        id: findBar
        visible: false
        anchors { left: parent.left; right: parent.right; top: head.bottom; margins: 10 }
        height: visible ? 32 : 0; radius: 9
        color: t.dark ? "#121216" : "#f1f1f4"
        border.color: findInput.activeFocus ? Qt.rgba(t.acc.r, t.acc.g, t.acc.b, .6) : t.line; border.width: 1
        TextInput {
            id: findInput
            anchors { left: parent.left; leftMargin: 10; right: findHint.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
            color: t.fg; clip: true; font { family: t.sans; pixelSize: 12 }
            onTextChanged: { body.deselect(); pv.findNext(false) }
            Keys.onReturnPressed: (e) => pv.findNext(e.modifiers & Qt.ShiftModifier)
            Keys.onEscapePressed: { findBar.visible = false; pv.forceActiveFocus() }
            Text { visible: !findInput.text; text: "Find in this clip"; color: t.mut; font: findInput.font }
        }
        Text { id: findHint; anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } text: "↵ next  ⇧↵ previous"; color: t.mut; font { family: t.sans; pixelSize: 10 } }
    }

    // body
    Flickable {
        id: flick
        visible: !isImage
        anchors { left: parent.left; right: parent.right; top: findBar.visible ? findBar.bottom : head.bottom; bottom: foot.top; margins: 14 }
        contentWidth: width; contentHeight: body.contentHeight + 8
        clip: true; boundsBehavior: Flickable.StopAtBounds
        TextEdit {
            id: body
            width: flick.width
            readOnly: true; selectByMouse: true; selectByKeyboard: true
            wrapMode: TextEdit.Wrap
            textFormat: TextEdit.PlainText
            text: d.value || ""
            color: t.fg; selectionColor: Qt.rgba(t.acc.r, t.acc.g, t.acc.b, .45); selectedTextColor: t.fg
            horizontalAlignment: d.rtl ? TextEdit.AlignRight : TextEdit.AlignLeft
            font.family: d.rtl ? t.arabic : (isMono ? t.mono : t.sans)
            font.pixelSize: Math.round((isMono ? 13 : 14) * pv.zoom)
            Keys.forwardTo: [pv]
        }
    }
    Image {
        visible: isImage
        anchors { left: parent.left; right: parent.right; top: head.bottom; bottom: foot.top; margins: 16 }
        source: isImage ? d.imageUrl : ""
        fillMode: Image.PreserveAspectFit
        asynchronous: true
        scale: pv.zoom
        smooth: true; mipmap: true
    }

    // footer: key hints, or a short status after an action
    Item {
        id: foot
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        height: 40
        Rectangle { width: parent.width; height: 1; color: t.line }
        Text {
            anchors.centerIn: parent; visible: pv.flash !== ""
            text: pv.flash; color: t.fg; font { family: t.sans; pixelSize: 12; weight: Font.Medium }
        }
        Row {
            anchors.centerIn: parent; spacing: 14; visible: pv.flash === ""
            Repeater {
                model: isImage ? [["Space", "close"], ["↵", "paste"], ["^+ ^−", "zoom"]]
                               : [["Space", "close"], ["^F", "find"], ["^B", "format"], ["^C", "copy"], ["^+ ^−", "zoom"]]
                Row {
                    spacing: 5
                    Kbd { label: modelData[0]; small: true }
                    Text { text: modelData[1]; color: t.mut; anchors.verticalCenter: parent.verticalCenter; font { family: t.sans; pixelSize: 11 } }
                }
            }
        }
    }
}
