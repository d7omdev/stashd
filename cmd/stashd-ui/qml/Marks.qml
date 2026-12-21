import QtQuick

// Bulk-selection state: row index -> true.
QtObject {
    property var set: ({})
    property int count: 0
    property int anchor: -1

    function assign(m) { set = m; count = Object.keys(m).length }
    function clear() { assign({}); anchor = -1 }
    function range(a, b) {
        var m = {}
        for (var i = Math.min(a, b); i <= Math.max(a, b); i++) m[i] = true
        assign(m)
    }
    function all(n) { range(0, n - 1) }
    function toggle(i) {
        var m = Object.assign({}, set)
        if (m[i]) delete m[i]; else m[i] = true
        assign(m); anchor = i
    }
    function rows() { return Object.keys(set).map(Number) }
}
