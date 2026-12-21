import QtQuick

// Title bar, search field and kind tabs.
Column {
    id: hd
    required property var th
    required property Item keyTarget
    property alias search: search
    signal openSettings()
    spacing: 10

    Item {
        width: parent.width; height: 30
        Row {
            spacing: 9; height: parent.height
            Rectangle {   // mini app icon: accent tile, white board, silver clip (same as the tray icon)
                width: 20; height: 20; radius: 6; color: th.acc; anchors.verticalCenter: parent.verticalCenter
                Rectangle { x: 4; y: 4; width: 12; height: 14; radius: 2; color: "#ffffff" }
                Image { x: 4; y: 5; width: 12; height: 12; sourceSize: Qt.size(48, 48); source: th.svg("mark", Qt.darker(th.acc, 1.4)) }
                Rectangle { x: 7; y: 2; width: 6; height: 3.5; radius: 1.5; color: "#d6dcf0"; border.width: 1; border.color: th.acc }
            }
            Text { text: "Stashd"; color: th.fg; font { family: th.sans; pixelSize: 13; weight: Font.DemiBold } anchors.verticalCenter: parent.verticalCenter }
            Rectangle {
                height: 18; width: cnt.implicitWidth + 14; radius: 9; color: th.s2; anchors.verticalCenter: parent.verticalCenter
                Text { id: cnt; anchors.centerIn: parent; text: clipCount.toLocaleString(Qt.locale("en_US"), 'f', 0); color: th.mut; font { family: th.sans; pixelSize: 11; weight: Font.Medium } }
            }
        }
        Rectangle {
            width: 28; height: 28; radius: 8; anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            color: gearMa.containsMouse ? th.s2 : "transparent"
            Image { anchors.centerIn: parent; width: 17; height: 17; sourceSize: Qt.size(34, 34); source: th.svg("gear", gearMa.containsMouse ? th.fg : th.mut) }
            MouseArea { id: gearMa; anchors.fill: parent; hoverEnabled: true; onClicked: hd.openSettings() }
        }
    }
    Rectangle {
        width: parent.width; height: 42; radius: 12; color: th.s1
        border.color: th.line; border.width: 1
        Image { id: sic; x: 12; anchors.verticalCenter: parent.verticalCenter; width: 17; height: 17; sourceSize: Qt.size(34, 34); source: th.svg("search", th.mut) }
        TextInput {
            id: search
            anchors { left: sic.right; leftMargin: 10; right: slash.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
            color: th.fg; selectionColor: th.acc; font { family: th.sans; pixelSize: 14 }
            clip: true
            onTextChanged: th.send({ op: "filter", query: text })
            Keys.forwardTo: [hd.keyTarget]
            Text { visible: !search.text; text: "Search your stash…"; color: th.mut; font: search.font }
        }
        Kbd { id: slash; label: "/"; anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
    }
    KindTabs { width: parent.width; th: hd.th }
}
