import QtQuick
import "Icons.js" as Ic

QtObject {
    readonly property SystemPalette pal: SystemPalette {}

    // Some platform themes (qt6ct) never say light or dark. Then the palette tells,
    // unless it is Qt's built-in #efefef one: nobody chose that, so stay dark.
    readonly property bool systemDark: {
        var scheme = Qt.styleHints.colorScheme
        if (scheme !== Qt.ColorScheme.Unknown) return scheme !== Qt.ColorScheme.Light
        return Qt.colorEqual(pal.window, "#efefef") || isDark(pal.window)
    }
    readonly property bool dark: appTheme === "system" ? systemDark : appTheme !== "light"
    readonly property color acc: appAccent
    property color s1: dark ? "#1a1a20" : "#ffffff"
    property color s2: dark ? "#23232b" : "#eeeef2"
    readonly property color raised: dark ? s1 : "#ffffff"
    readonly property color lift: dark ? s2 : "#ffffff"
    readonly property color well: dark ? "#121216" : "#f1f1f4"
    readonly property color page: dark ? "#141418" : "#f7f7f9"
    readonly property color fg: dark ? "#ececf2" : "#17171c"
    readonly property color mut: dark ? "#8b8b98" : "#55555f"
    readonly property color line: dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.09)
    readonly property color ring: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.07)
    readonly property int corner: appCompositorDecorations ? 0 : 20   // window corners
    readonly property int edge: appCompositorDecorations ? 0 : 1      // window outline
    readonly property string sans: "Inter"
    readonly property string arabic: "Noto Sans Arabic"
    readonly property string mono: "JetBrains Mono"

    function luminance(c) {   // WCAG relative luminance
        var lin = v => v <= .04045 ? v / 12.92 : Math.pow((v + .055) / 1.055, 2.4)
        return .2126 * lin(c.r) + .7152 * lin(c.g) + .0722 * lin(c.b)
    }
    function isDark(c) { return luminance(c) < .18 }
    function kindColor(k) {
        if (k === "url") return dark ? "#7cb7ff" : "#2563eb"
        if (k === "code") return dark ? "#6ee7b7" : "#059669"
        if (k === "color") return dark ? "#c4b5fd" : "#7c3aed"
        if (k === "path") return dark ? "#fcd34d" : "#b45309"
        return mut
    }
    function svg(name, c) { return Ic.svg(name, c) }
    function send(cmd) { control.setData(control.index(0, 0), JSON.stringify(cmd), 0x0100) }
}
