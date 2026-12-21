import QtQuick

// Keycap: small raised key. `lit` paints it with the accent (selected row).
Rectangle {
    id: k
    property var label: ""
    property bool lit: false
    property bool small: false
    readonly property var w: Window.window
    implicitWidth: Math.max(small ? 20 : 22, t.implicitWidth + 10)
    implicitHeight: small ? 20 : 22
    width: implicitWidth; height: implicitHeight
    radius: 7
    color: lit ? w.acc : w.s1
    border.color: lit ? "transparent" : (w.dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.08)); border.width: 1
    Behavior on color { ColorAnimation { duration: 140 } }
    Rectangle {   // bottom lip gives the key its depth
        z: -1; anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: -1 }
        height: parent.height; radius: parent.radius
        color: lit ? Qt.darker(w.acc, 1.6) : (w.dark ? Qt.rgba(0,0,0,.4) : Qt.rgba(0,0,0,.08))
    }
    Text {
        id: t; anchors.centerIn: parent; text: k.label
        color: lit ? "#ffffff" : w.mut
        font { family: "Inter"; pixelSize: 10.5; weight: Font.DemiBold }
    }
}
