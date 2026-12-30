import QtQuick

// "Clip deleted", with Undo, while the deleted clips can still be put back.
Rectangle {
    id: toast
    required property var th
    property int count: 0
    signal undo()
    visible: count > 0
    width: row.width + 20; height: 40; radius: 12
    color: th.lift
    border.color: th.ring; border.width: 1
    MouseArea { anchors.fill: parent }   // don't click through to the row below
    Row {
        id: row
        anchors.centerIn: parent; spacing: 12
        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: toast.count > 1 ? toast.count + " clips deleted" : "Clip deleted"
            color: th.fg; font { family: th.sans; pixelSize: 13 }
            Accessible.role: Accessible.AlertMessage
            Accessible.name: text
        }
        Rectangle {
            width: act.width + 18; height: 28; radius: 8
            color: ma.containsMouse ? th.line : "transparent"
            Accessible.role: Accessible.Button
            Accessible.name: "Undo delete"
            Accessible.onPressAction: toast.undo()
            Row {
                id: act
                anchors.centerIn: parent; spacing: 7
                Text { anchors.verticalCenter: parent.verticalCenter; text: "Undo"; color: th.fg; font { family: th.sans; pixelSize: 13; weight: Font.DemiBold } }
                Kbd { anchors.verticalCenter: parent.verticalCenter; label: "^Z"; small: true }
            }
            MouseArea { id: ma; anchors.fill: parent; hoverEnabled: true; onClicked: toast.undo() }
        }
    }
}
