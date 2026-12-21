import QtQuick
import "Highlight.js" as Hl

// One clip's title line; matches of `query` are highlighted.
Text {
    required property var th
    required property string kind
    required property string title
    required property bool rtl
    property string query: ""
    property int px: 14
    readonly property bool mono: kind === "code" || kind === "path" || kind === "color"
    text: query ? Hl.html(title, query, "" + th.acc) : title
    textFormat: query ? Text.StyledText : Text.PlainText
    elide: kind === "path" ? Text.ElideLeft : Text.ElideRight
    horizontalAlignment: rtl ? Text.AlignRight : Text.AlignLeft
    color: th.fg
    font.family: rtl ? th.arabic : (mono ? th.mono : th.sans)
    font.pixelSize: mono ? 12 : px
}
