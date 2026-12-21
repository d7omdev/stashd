import QtQuick

Rectangle {
    required property var th
    signal clicked()
    x: 10; width: 30; height: 30; radius: 9; anchors.verticalCenter: parent.verticalCenter
    color: ma.containsMouse ? th.s2 : "transparent"
    Image { anchors.centerIn: parent; width: 18; height: 18; sourceSize: Qt.size(36, 36); source: th.svg("back", th.fg) }
    MouseArea { id: ma; anchors.fill: parent; hoverEnabled: true; onClicked: parent.clicked() }
}
