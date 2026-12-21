import QtQuick
import "Highlight.js" as Hl

// Icon tile for a non-image clip; colour clips show the colour itself.
Rectangle {
    required property var th
    required property string kind
    required property string value
    property int iconPx: 16
    Image {
        visible: kind !== "color"; anchors.centerIn: parent; width: iconPx; height: iconPx; sourceSize: Qt.size(iconPx * 2, iconPx * 2)
        source: th.svg(Hl.iconName(kind, value), th.kindColor(kind))
    }
    Rectangle {
        visible: kind === "color"; anchors.fill: parent; radius: parent.radius
        color: kind === "color" ? value : "transparent"; border.color: Qt.rgba(1,1,1,.18); border.width: 1
    }
}
