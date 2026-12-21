import QtQuick

// Footer: a divider line over [key, label] hint pairs.
Item {
    required property var th
    property var hints: []
    height: 42
    Rectangle { width: parent.width; height: 1; color: th.line }
    Row {
        anchors.centerIn: parent
        spacing: 18
        Repeater {
            model: hints
            Row {
                spacing: 5; anchors.verticalCenter: parent.verticalCenter
                Kbd { label: modelData[0]; small: true }
                Text { text: modelData[1]; color: th.mut; font { family: th.sans; pixelSize: 12 } anchors.verticalCenter: parent.verticalCenter }
            }
        }
    }
}
