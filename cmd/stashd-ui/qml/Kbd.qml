import QtQuick

// Keycap: small raised key. `lit` paints it with the accent (selected row).
// Colours come from the global appTheme/appAccent context properties, so it works
// in any window (Window.window is null while delegates are being created).
Rectangle {
    id: k
    property var label: ""
    property bool lit: false
    property bool small: false
    readonly property bool dark: appTheme === "system" ? Qt.styleHints.colorScheme !== Qt.ColorScheme.Light : appTheme !== "light"
    readonly property color acc: appAccent
    implicitWidth: Math.max(small ? 20 : 22, t.implicitWidth + 10)
    implicitHeight: small ? 20 : 22
    width: implicitWidth; height: implicitHeight
    radius: 7
    color: lit ? acc : (dark ? "#1a1a20" : "#ffffff")
    border.color: lit ? "transparent" : (dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.08)); border.width: 1
    Behavior on color { ColorAnimation { duration: 140 } }
    Rectangle {   // bottom lip gives the key its depth
        z: -1; anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: -1 }
        height: parent.height; radius: parent.radius
        color: lit ? Qt.darker(k.acc, 1.6) : (dark ? Qt.rgba(0,0,0,.4) : Qt.rgba(0,0,0,.08))
    }
    Text {
        id: t; anchors.centerIn: parent; text: k.label
        color: lit ? "#ffffff" : (dark ? "#8b8b98" : "#55555f")
        font { family: "Inter"; pixelSize: 11; weight: Font.DemiBold }
    }
}
