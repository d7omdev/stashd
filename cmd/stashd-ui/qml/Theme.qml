import QtQuick
import "Icons.js" as Ic

QtObject {
    readonly property SystemPalette pal: SystemPalette {}
    readonly property var own: JSON.parse(appColorsJson)   // "colors" in settings.json; empty strings when unset
    readonly property bool palette: appTheme === "palette"
    readonly property bool ownPage: palette || !!own.background
    readonly property bool tinted: ownPage || !!own.surface
    readonly property bool ownAccent: palette || !!own.accent

    // Some platform themes (qt6ct) never say light or dark. Then the palette tells,
    // unless it is Qt's built-in #efefef one: nobody chose that, so stay dark.
    readonly property bool systemDark: {
        var scheme = Qt.styleHints.colorScheme
        if (scheme !== Qt.ColorScheme.Unknown) return scheme !== Qt.ColorScheme.Light
        return Qt.colorEqual(pal.window, "#efefef") || isDark(pal.window)
    }
    readonly property bool dark: ownPage ? isDark(page0)
                               : appTheme === "system" ? systemDark : appTheme !== "light"
    readonly property color page0: own.background || pal.window

    // Stashd's own colours. flake.nix replaces these by exact text.
    readonly property QtObject stock: QtObject {
        property color s1: dark ? "#1a1a20" : "#ffffff"
        property color s2: dark ? "#23232b" : "#eeeef2"
        readonly property color well: dark ? "#121216" : "#f1f1f4"
        readonly property color page: dark ? "#141418" : "#f7f7f9"
        readonly property color fg: dark ? "#ececf2" : "#17171c"
        readonly property color mut: dark ? "#8b8b98" : "#55555f"
    }
    readonly property color page: own.background || (palette ? pal.window : stock.page)
    readonly property color s1: own.surface || (palette ? pal.base : stock.s1)
    readonly property color fg: own.text || (palette ? pal.text : stock.fg)
    readonly property color mut: own.muted || (palette ? readable(mix(page, pal.placeholderText, pal.placeholderText.a)) : stock.mut)
    readonly property color acc: own.accent || (palette ? readable(pal.highlight) : appAccent)
    readonly property color accInk: ownAccent && luminance(acc) > .3 ? "#121216" : "#ffffff"
    readonly property color alt: mix(s1, fg, .08)
    property color s2: tinted ? alt : stock.s2
    readonly property color raised: s1
    readonly property color lift: dark ? s2 : s1
    readonly property color well: tinted ? Qt.darker(page, dark ? 1.2 : 1.04) : stock.well
    readonly property color line: dark ? Qt.rgba(1,1,1,.06) : Qt.rgba(0,0,0,.09)
    readonly property color ring: dark ? Qt.rgba(1,1,1,.07) : Qt.rgba(0,0,0,.07)
    readonly property int corner: appCompositorDecorations ? 0 : 20   // window corners
    readonly property int edge: appCompositorDecorations ? 0 : 1      // window outline
    readonly property string sans: "Inter"
    readonly property string arabic: "Noto Sans Arabic"
    readonly property string mono: "JetBrains Mono"

    function mix(a, b, t) { return Qt.rgba(a.r + (b.r - a.r) * t, a.g + (b.g - a.g) * t, a.b + (b.b - a.b) * t, 1) }
    function luminance(c) {   // WCAG relative luminance
        var lin = v => v <= .04045 ? v / 12.92 : Math.pow((v + .055) / 1.055, 2.4)
        return .2126 * lin(c.r) + .7152 * lin(c.g) + .0722 * lin(c.b)
    }
    function isDark(c) { return luminance(c) < .18 }
    function contrast(a, b) {
        var x = luminance(a), y = luminance(b)
        return (Math.max(x, y) + .05) / (Math.min(x, y) + .05)
    }
    // Moves a palette colour towards the text colour until it can be read as small print.
    function readable(c) {
        for (var t = 0; t < 1; t += .1) {
            var m = mix(c, fg, t)
            if (Math.min(contrast(m, page), contrast(m, s1)) >= 3) return m
        }
        return fg
    }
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
