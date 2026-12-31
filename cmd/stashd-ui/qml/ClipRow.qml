import QtQuick
import QtQuick.Effects

// List delegate: icon or thumbnail, title, meta line, pin, number key.
Item {
    id: row
    required property var th
    required property int index
    required property string value
    required property string title
    required property string meta
    required property string kind
    required property bool pinned
    required property bool rtl
    required property int number
    required property string imageUrl
    property bool marked: false
    property string query: ""
    signal entered()
    signal clicked(int modifiers)

    readonly property bool sel: ListView.isCurrentItem
    readonly property bool isImage: kind === "image"
    width: ListView.view.width; height: appCompact ? 38 : 54

    Rectangle {   // selected row lifts: raised surface + accent edge
        anchors { fill: parent; topMargin: row.marked ? 1 : 0; bottomMargin: row.marked ? 1 : 0 }
        radius: 13
        color: row.marked ? Qt.rgba(th.acc.r, th.acc.g, th.acc.b, th.dark ? .10 : .08) : row.sel ? th.raised : (ma.containsMouse ? Qt.rgba(th.dark ? 1 : 0, th.dark ? 1 : 0, th.dark ? 1 : 0, .025) : "transparent")
        border.width: row.sel ? (th.dark ? 1 : 1.5) : 0
        border.color: Qt.rgba(th.acc.r, th.acc.g, th.acc.b, th.dark ? .55 : 1)
        Behavior on color { ColorAnimation { duration: 120 } }
    }
    Item {
        id: lead
        x: isImage ? (appCompact ? 5 : 6) : 10; width: appCompact ? (isImage ? 30 : 26) : (isImage ? 42 : 34); height: width; anchors.verticalCenter: parent.verticalCenter
        KindTile {
            visible: !row.isImage; anchors.fill: parent; radius: 10
            th: row.th; kind: row.kind; value: row.value; iconPx: appCompact ? 14 : 16
            color: th.lift
            border.color: th.dark ? "transparent" : Qt.rgba(0,0,0,.06); border.width: th.dark ? 0 : 1
        }
        Image {
            visible: row.isImage
            anchors.fill: parent; source: row.isImage ? row.imageUrl : ""; fillMode: Image.PreserveAspectCrop
            sourceSize: Qt.size(84, 84)
            layer.enabled: row.isImage
            layer.effect: MultiEffect {
                maskEnabled: true; maskSource: thumbMask
                maskThresholdMin: 0.5; maskSpreadAtMin: 1.0
            }
        }
        Item {
            id: thumbMask; anchors.fill: parent; visible: false; layer.enabled: true; layer.smooth: true
            Rectangle { anchors.fill: parent; radius: 10; color: "black" }
        }
        Rectangle {   // hairline ring over the thumbnail
            visible: row.isImage; anchors.fill: parent; radius: 10; color: "transparent"
            border.color: Qt.rgba(1, 1, 1, th.dark ? .1 : .0); border.width: 1
        }
    }
    Column {
        anchors { left: lead.right; leftMargin: 12; right: pinIc.left; rightMargin: 8; verticalCenter: parent.verticalCenter }
        spacing: 2
        Item {
            width: parent.width; height: 19
            ClipTitle { width: parent.width; th: row.th; kind: row.kind; title: row.title; rtl: row.rtl; query: row.query }
        }
        Text { visible: !appCompact; width: parent.width; text: row.meta; color: th.mut; elide: Text.ElideRight; font { family: th.sans; pixelSize: 12 } }
    }
    Image {
        id: pinIc
        visible: row.pinned
        anchors { right: num.left; rightMargin: row.pinned ? 8 : 0; verticalCenter: parent.verticalCenter }
        width: row.pinned ? 14 : 0; height: 14; sourceSize: Qt.size(28, 28); source: th.svg("pin", th.acc)
    }
    Kbd {
        id: num
        anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter }
        label: row.number > 0 ? row.number : ""
        lit: row.sel
        opacity: row.number > 0 && !row.marked ? 1 : 0
    }
    Rectangle {   // bulk-delete mark
        visible: row.marked
        anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter }
        width: 18; height: 18; radius: 9; color: th.acc
        Image { anchors.centerIn: parent; width: 11; height: 11; sourceSize: Qt.size(22, 22); source: th.svg("check", th.ownAccent ? th.accInk : th.dark ? "#121216" : "#ffffff") }
    }
    MouseArea {
        id: ma; anchors.fill: parent; hoverEnabled: true
        onEntered: row.entered()
        onClicked: (m) => row.clicked(m.modifiers)
    }
}
