import QtQuick

// Segmented kind filter.
Rectangle {
    id: seg
    required property var th
    readonly property var kinds: [["All", "all"], ["Pinned", "pinned"], ["Text", "text"], ["Links", "url"], ["Code", "code"], ["Images", "image"]]
    readonly property int current: Math.max(0, kinds.findIndex(k => k[1] === (appKind || "all")))
    readonly property real cell: (width - 6) / kinds.length
    height: 32; radius: 11
    color: th.dark ? th.s1 : th.tinted ? th.well : "#e9e9ee"; border.color: th.line; border.width: 1
    Rectangle {
        y: 3; height: parent.height - 6; radius: 8
        width: seg.cell
        x: 3 + seg.current * width
        color: th.lift
        border.color: th.dark ? Qt.rgba(1,1,1,.05) : Qt.rgba(0,0,0,.06); border.width: 1
        Behavior on x { SpringAnimation { spring: 4; damping: 0.3; epsilon: 0.25 } }
    }
    Row {
        anchors.fill: parent; anchors.margins: 3
        Repeater {
            model: seg.kinds
            Item {
                width: seg.cell; height: parent.height
                Text {
                    anchors.centerIn: parent; text: modelData[0]
                    color: index === seg.current ? th.fg : th.mut
                    font { family: th.sans; pixelSize: 12; weight: Font.Medium }
                    Behavior on color { ColorAnimation { duration: 180 } }
                }
                MouseArea { anchors.fill: parent; onClicked: th.send({ op: "kind", kind: modelData[1] }) }
            }
        }
    }
}
