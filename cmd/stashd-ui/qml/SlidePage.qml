import QtQuick

// A page (Preview, Settings) that slides over the list and takes keyboard focus when opened.
Item {
    id: wrap
    required property var th
    property bool open: false
    property alias sourceComponent: loader.sourceComponent
    clip: layer.x > 0
    visible: layer.shownFrac > 0.001

    onOpenChanged: if (open) Qt.callLater(() => { if (loader.item) loader.item.forceActiveFocus() })

    Rectangle {
        id: layer
        width: parent.width; height: parent.height
        radius: th.corner
        color: th.page
        // Animate a 0..1 progress, not x, so resizing the window never slides the page.
        property real shownFrac: wrap.open ? 1 : 0
        Behavior on shownFrac { SpringAnimation { spring: 4.5; damping: 0.4; epsilon: 0.002 } }
        x: Math.round((1 - shownFrac) * width)
        border.color: th.ring; border.width: th.edge
        clip: true
        Loader {
            id: loader
            anchors.fill: parent; anchors.margins: th.edge
            active: wrap.open || wrap.visible
            onLoaded: if (wrap.open) item.forceActiveFocus()
            focus: wrap.open
        }
    }
}
