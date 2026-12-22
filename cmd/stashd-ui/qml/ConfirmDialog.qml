import QtQuick

// Delete confirmation: one pinned clip, or `count` marked clips when `many`.
Rectangle {
    id: dlg
    required property var th
    property bool many: false
    property int count: 0
    signal answered(bool yes)
    radius: th.corner
    color: Qt.rgba(0, 0, 0, .55)
    MouseArea { anchors.fill: parent }
    Rectangle {
        anchors.centerIn: parent; width: 300; height: 132; radius: 16
        color: th.raised
        border.color: th.dark ? Qt.rgba(1,1,1,.1) : Qt.rgba(0,0,0,.1); border.width: 1
        Column {
            anchors { left: parent.left; right: parent.right; top: parent.top; margins: 18 }
            spacing: 6
            Text { text: dlg.many ? "Delete " + dlg.count + " clips?" : "Delete this pinned clip?"; color: th.fg; font { family: th.sans; pixelSize: 14; weight: Font.DemiBold } }
            Text { width: parent.width; text: dlg.many ? "The selected clips will be removed, pinned ones included. This can't be undone." : "Pinned clips are kept on purpose. This can't be undone."; color: th.mut; wrapMode: Text.Wrap; font { family: th.sans; pixelSize: 12 } }
        }
        Row {
            anchors { right: parent.right; bottom: parent.bottom; margins: 14 }
            spacing: 8
            Rectangle {
                width: 84; height: 30; radius: 9; color: noMa.containsMouse ? th.s2 : "transparent"
                border.color: th.line; border.width: 1
                Text { anchors.centerIn: parent; text: "Cancel  Esc"; color: th.fg; font { family: th.sans; pixelSize: 12; weight: Font.Medium } }
                MouseArea { id: noMa; anchors.fill: parent; hoverEnabled: true; onClicked: dlg.answered(false) }
            }
            Rectangle {
                width: 96; height: 30; radius: 9; color: yesMa.containsMouse ? "#ef4444" : "#dc2626"
                Text { anchors.centerIn: parent; text: "Delete"; color: "#ffffff"; font { family: th.sans; pixelSize: 12; weight: Font.DemiBold } }
                MouseArea { id: yesMa; anchors.fill: parent; hoverEnabled: true; onClicked: dlg.answered(true) }
            }
        }
    }
}
