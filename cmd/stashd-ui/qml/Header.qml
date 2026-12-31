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
            Rectangle {   // brand mark: accent tile with the bold S
                width: 22; height: 22; radius: 7; anchors.verticalCenter: parent.verticalCenter
                gradient: Gradient {
                    GradientStop { position: 0; color: Qt.lighter(th.acc, 1.12) }
                    GradientStop { position: 1; color: Qt.darker(th.acc, 1.45) }
                }
                Image { anchors.centerIn: parent; width: 16; height: 16; sourceSize: Qt.size(64, 64); source: th.svg("mark", th.accInk) }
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
            color: th.fg; selectionColor: th.acc; selectedTextColor: th.accInk; font { family: th.sans; pixelSize: 14 }
            clip: true
            onTextChanged: th.send({ op: "filter", query: text })
            Keys.forwardTo: [hd.keyTarget]
            Text { visible: !search.text; text: "Search your stash…"; color: th.mut; font: search.font }
        }
        Kbd { id: slash; label: "/"; anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
    }
    KindTabs { width: parent.width; th: hd.th }
}
