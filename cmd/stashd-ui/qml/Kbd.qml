import QtQuick

// Keycap: small raised key. `lit` paints it with the accent (selected row).
Rectangle {
    id: k
    property var label: ""
    property bool lit: false
    property bool small: false
    Theme { id: th }
    readonly property color ink: lit ? "#ffffff" : th.mut
    implicitWidth: Math.max(small ? 20 : 22, t.implicitWidth + 10)
    implicitHeight: small ? 20 : 22
    width: implicitWidth; height: implicitHeight
    radius: 7
    color: lit ? th.acc : th.raised
    border.color: lit ? "transparent" : (th.dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.08)); border.width: 1
    Behavior on color { ColorAnimation { duration: 140 } }
    Rectangle {   // bottom lip gives the key its depth
        z: -1; anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: -1 }
        height: parent.height; radius: parent.radius
        color: lit ? Qt.darker(th.acc, 1.6) : (th.dark ? Qt.rgba(0,0,0,.4) : Qt.rgba(0,0,0,.08))
    }
    Image {   // Enter shows as a real icon, not a glyph
        visible: k.label === "↵"; anchors.centerIn: parent; width: 12; height: 12; sourceSize: Qt.size(24, 24)
        source: th.svg("enter", ink)
    }
    Text {
        id: t; anchors.centerIn: parent; text: k.label; visible: k.label !== "↵"
        color: ink
        font { family: th.sans; pixelSize: 11; weight: Font.DemiBold }
    }
}
