import QtQuick
import QtQuick.Window
import "Highlight.js" as Hl

Window {
    id: win
    width: 408 + pad * 2; height: 656 + pad * 2
    visible: appShowWindow
    flags: Qt.FramelessWindowHint | Qt.Window
    color: "transparent"
    title: "Stashd"

    readonly property int pad: appCompositorDecorations ? 0 : 30   // room for the shadow around the card
    property bool settingsOpen: appOpenSettings
    property bool previewOpen: false
    property bool reportFrame: false
    // Clips waiting for the delete dialog's answer, by their "recorded" key: a new
    // copy can arrive meanwhile and shift every row.
    property var confirmKeys: []
    property bool confirmMany: false
    readonly property bool confirming: confirmKeys.length > 0
    readonly property string rowKind: list.currentItem ? list.currentItem.kind : ""
    readonly property bool opensOnSpace: appOpenOnSpace && (rowKind === "url" || rowKind === "path")
    readonly property TextInput search: header.search

    Theme { id: theme }
    Marks { id: marks }

    function act(op, extra) {
        var r = list.currentIndex
        if (r < 0) return
        theme.send(Object.assign({ op: op, row: r }, extra))
    }
    function extendMarks(dir) {
        if (marks.anchor < 0) marks.anchor = list.currentIndex
        if (dir > 0) list.incrementCurrentIndex(); else list.decrementCurrentIndex()
        marks.range(marks.anchor, list.currentIndex)
    }
    function keepSelection() {
        if (list.count > 0 && (list.currentIndex < 0 || list.currentIndex >= list.count)) list.currentIndex = 0
    }
    function keyAt(row) { return clips.data(clips.index(row, 0), 0x010A) }   // roleRecorded in model.go
    function askDelete() {
        if (marks.count > 0) { confirmMany = true; confirmKeys = marks.rows().map(keyAt); return }
        if (list.currentItem && list.currentItem.pinned && appProtectPinned) { confirmMany = false; confirmKeys = [keyAt(list.currentIndex)] }
        else act("delete", {})
    }
    function answerDelete(yes) {
        var keys = confirmKeys
        confirmKeys = []
        if (!yes) return
        theme.send({ op: "deleteKeys", keys: keys })
        marks.clear()
    }

    Rectangle {   // demo backdrop for screenshots on machines without a compositor
        visible: appDemoBackdrop
        anchors.fill: parent
        gradient: Gradient {
            GradientStop { position: 0; color: theme.dark ? "#1d2233" : "#cfd6e6" }
            GradientStop { position: 1; color: theme.dark ? "#08080a" : "#eef0f5" }
        }
    }

    Item {
        id: cardWrap
        anchors.fill: parent
        anchors.margins: pad
        Component.onCompleted: openAnim.start()
        NumberAnimation { id: openAnim; target: cardWrap; property: "opacity"; from: 0; to: 1; duration: 120; easing.type: Easing.OutQuad }

        Repeater {   // soft shadow: stacked translucent rounded rects, static and inside the window margin
            model: appCompositorDecorations ? 0 : 22
            Rectangle {
                readonly property int g: index + 1
                x: -g; y: 8 - g; width: cardWrap.width + g * 2; height: cardWrap.height + g * 2
                radius: 20 + g
                color: Qt.rgba(0, 0, 0, theme.dark ? .016 : .006)
            }
        }
        Rectangle {
            anchors.fill: parent
            radius: theme.corner
            gradient: Gradient {
                GradientStop { position: 0; color: theme.dark ? "#17171c" : "#fbfbfc" }
                GradientStop { position: 1; color: theme.dark ? "#111115" : "#f2f2f5" }
            }
        }
        Rectangle {
            anchors.fill: parent; radius: theme.corner; color: theme.ownPage ? theme.page : "transparent"
            border.color: theme.ring; border.width: theme.edge
        }

        Header {
            id: header
            th: theme
            keyTarget: keys
            anchors { left: parent.left; right: parent.right; top: parent.top; margins: 14 }
            onOpenSettings: win.settingsOpen = true
        }

        ListView {
            id: list
            anchors { left: parent.left; right: parent.right; top: header.bottom; bottom: foot.top; leftMargin: 8; rightMargin: 8; topMargin: 2 }
            clip: true
            model: clips
            currentIndex: 0
            boundsBehavior: Flickable.StopAtBounds
            highlightMoveDuration: 0
            bottomMargin: 10
            section.property: "group"
            section.delegate: Item {
                width: list.width; height: 34
                Text { x: 10; y: 14; text: section.toUpperCase(); color: theme.mut; font { family: theme.sans; pixelSize: 11; weight: Font.DemiBold; letterSpacing: 0.7 } }
                Text { anchors.right: parent.right; anchors.rightMargin: 10; y: 14; text: groupCounts[section] || ""; color: theme.mut; opacity: .7; font { family: theme.sans; pixelSize: 11; weight: Font.Medium } }
            }
            delegate: ClipRow {
                th: theme
                marked: marks.set[index] === true
                query: search.text
                onEntered: if (appHoverSelect) list.currentIndex = index
                onClicked: (mods) => {
                    if (mods & Qt.ShiftModifier) {
                        if (marks.anchor < 0) marks.anchor = list.currentIndex
                        marks.range(marks.anchor, index)
                        list.currentIndex = index
                        return
                    }
                    list.currentIndex = index
                    if (kind === "url" && mods & Qt.ControlModifier && appOpenLinks) act("openUrl", {})
                    else act("paste", {})
                }
            }
            Text {
                anchors.centerIn: parent; visible: list.count === 0
                text: search.text ? "Nothing matches “" + search.text + "”" : "Copy something and it shows up here"
                color: theme.mut; font { family: theme.sans; pixelSize: 13 }
            }
        }

        UndoToast {
            z: 5; th: theme; count: appUndoCount
            anchors { horizontalCenter: parent.horizontalCenter; bottom: foot.top; bottomMargin: 12 }
            onUndo: theme.send({ op: "undo" })
        }

        FooterHints {
            id: foot
            th: theme
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            hints: marks.count > 0 ? [["Del", "delete " + marks.count], ["Ins", "mark"], ["Esc", "clear"]]
                 : [["1–9", "paste"], ["Space", win.opensOnSpace ? "open" : "preview"],
                    win.rowKind === "path" ? ["^O", "folder"] : ["Tab", "pins"], ["^P", "pin"]]
        }

        SlidePage {
            z: 9; anchors.fill: parent
            th: theme
            open: win.previewOpen
            sourceComponent: Preview {
                t: theme
                focus: true
                onClose: { win.previewOpen = false; keys.forceActiveFocus() }
            }
        }
        SlidePage {
            z: 10; anchors.fill: parent
            th: theme
            open: win.settingsOpen
            sourceComponent: Settings {
                t: theme
                focus: true
                onClose: { win.settingsOpen = false; keys.forceActiveFocus() }
            }
        }
        ConfirmDialog {
            z: 20; anchors.fill: parent
            th: theme
            visible: win.confirming
            many: win.confirmMany
            count: win.confirmKeys.length
            onAnswered: (yes) => win.answerDelete(yes)
        }
    }

    Item {
        id: keys
        focus: true
        Keys.onPressed: (e) => {
            var mod = e.modifiers, ctrl = mod & Qt.ControlModifier, shift = mod & Qt.ShiftModifier
            if (win.confirming) {
                if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter || e.key === Qt.Key_Y) win.answerDelete(true)
                else if (e.key === Qt.Key_Escape || e.key === Qt.Key_N) win.answerDelete(false)
                e.accepted = true
                return
            }
            if (e.key === Qt.Key_Down && shift) win.extendMarks(1)
            else if (e.key === Qt.Key_Up && shift) win.extendMarks(-1)
            else if (e.key === Qt.Key_Insert || (e.key === Qt.Key_Space && mod & (Qt.ControlModifier | Qt.AltModifier))) {
                // Insert marks and steps down, like a file manager. Ctrl+Space can be grabbed globally by the compositor, so Alt+Space works too.
                marks.toggle(list.currentIndex)
                if (e.key === Qt.Key_Insert) list.incrementCurrentIndex()
            }
            else if (e.key === Qt.Key_A && ctrl && (!search.activeFocus || search.text === "")) marks.all(list.count)
            else if (e.key === Qt.Key_Down || (e.key === Qt.Key_J && ctrl) || (e.key === Qt.Key_N && ctrl)) list.incrementCurrentIndex()
            else if (e.key === Qt.Key_Up || (e.key === Qt.Key_K && ctrl)) list.decrementCurrentIndex()
            else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) act(shift ? "pastePlain" : "paste", {})
            else if (e.key === Qt.Key_Space && (search.text === "" || shift)) {
                // Space opens links and paths; Shift+Space (or any other clip) previews, like clipse-gui
                if (win.opensOnSpace && !shift) act("open", {})
                else { act("preview", {}); win.previewOpen = true }
            }
            else if (e.key === Qt.Key_O && ctrl && win.rowKind === "path") act("openFolder", {})
            else if (e.key === Qt.Key_Tab) theme.send({ op: "kind", kind: appKind === "pinned" ? "all" : "pinned" })
            else if (e.key === Qt.Key_F && ctrl) { search.forceActiveFocus(); search.selectAll() }
            else if (e.key === Qt.Key_P && ctrl) act("pin", {})
            else if (e.key === Qt.Key_Z && ctrl && appUndoCount > 0) theme.send({ op: "undo" })
            // In the search text Del edits, unless there is nothing after the cursor to delete
            else if (e.key === Qt.Key_Delete && !(search.activeFocus && (search.selectedText || search.cursorPosition < search.text.length))) win.askDelete()
            else if (e.key === Qt.Key_Escape) {
                if (marks.count > 0) marks.clear()
                else if (search.text && appClearSearchOnEsc) search.text = ""
                else theme.send({ op: "close" })
            }
            else if (e.key >= Qt.Key_1 && e.key <= Qt.Key_9 && (mod & Qt.AltModifier || search.text === "")) {
                var n = e.key - Qt.Key_1
                if (n < list.count) { list.currentIndex = n; act("paste", {}) }
            }
            else if (e.key === Qt.Key_Slash && !search.activeFocus) search.forceActiveFocus()
            else if (!Hl.typeInto(search, e)) return
            e.accepted = true
        }
    }

    // --screenshot PATH: render, save the window (with alpha) and exit.
    Timer {
        running: appScreenshot !== "" && win.visible; interval: 1200
        onTriggered: win.contentItem.grabToImage(function (r) { r.saveToFile(appScreenshot); theme.send({ op: "shotDone" }) })
    }

    // Resident mode: Go shows/hides this window; reset and replay the open fade.
    onVisibleChanged: if (visible) { search.text = ""; list.currentIndex = 0; keys.forceActiveFocus(); openAnim.restart() }
    onFrameSwapped: if (reportFrame) { reportFrame = false; theme.send({ op: "shown" }) }

    Connections {
        target: clips
        function onModelReset() { marks.clear(); Qt.callLater(win.keepSelection) }   // later: the list may not have the new count yet
    }
}
