import QtQuick

Item {
    id: sw
    property bool checked: false
    signal toggled(bool value)
    Theme { id: th }
    width: 34; height: 20
    Rectangle {
        anchors.fill: parent; radius: 10
        color: sw.checked ? th.acc : th.tinted ? th.mix(th.s1, th.fg, .2) : (th.dark ? "#2e2e38" : "#d9d9e0")
        Behavior on color { ColorAnimation { duration: 140 } }
        border.color: th.dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.06); border.width: 1
    }
    Rectangle {
        id: knob
        width: 16; height: 16; radius: 8; y: 2
        x: sw.checked ? sw.width - width - 2 : 2
        Behavior on x { SpringAnimation { spring: 5; damping: 0.45; epsilon: 0.2 } }
        color: "#ffffff"
        border.color: Qt.rgba(0,0,0,.12); border.width: 1
    }
    MouseArea {
        anchors.fill: parent; cursorShape: Qt.PointingHandCursor
        onClicked: sw.toggled(!sw.checked)
    }
}
