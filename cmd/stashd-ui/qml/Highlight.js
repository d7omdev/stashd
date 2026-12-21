.pragma library

function esc(s) { return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;") }

// StyledText markup with every case-insensitive match of q in bold accent colour.
function html(text, q, col) {
    var ql = q.toLowerCase().trim()
    if (!ql) return esc(text)
    var lo = text.toLowerCase(), out = "", i = 0, j
    while ((j = lo.indexOf(ql, i)) >= 0) {
        out += esc(text.slice(i, j)) + '<font color="' + col + '"><b>' + esc(text.slice(j, j + ql.length)) + "</b></font>"
        i = j + ql.length
    }
    return out + esc(text.slice(i))
}

// Icon name for a clip: a copied path is shown as a file when its last part has an extension.
function iconName(kind, value) {
    if (kind !== "path") return kind
    var last = value.trim().split("/").pop()
    return /.\.[A-Za-z0-9]{1,8}$/.test(last) ? "file" : "path"
}

// Type-to-search: route a key press into `input` (a TextInput) when it isn't focused.
// Returns true when the key was consumed.
function typeInto(input, e) {
    if (input.activeFocus) return false
    if (e.key === Qt.Key_Backspace) {
        if (!input.text) return false
        input.forceActiveFocus()
        input.text = input.text.slice(0, -1)
    } else if (e.text.length > 0 && e.text >= " " && e.text !== "\x7f" && !(e.modifiers & (Qt.ControlModifier | Qt.MetaModifier))) {
        input.forceActiveFocus()
        input.text += e.text
    } else return false
    input.cursorPosition = input.text.length
    return true
}
