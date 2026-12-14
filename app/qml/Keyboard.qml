import QtQuick

// Large on-screen keyboard.
//  full: false → romaji/English answers (lowercase, - and ').
//  full: true  → notes and tokens: Shift (one capital), and a ?123 layer.
Item {
    id: kb
    property real u: 1
    property string fontFamily: ""
    property bool canSubmit: false
    property bool full: false
    property string enterLabel: "Enter"
    property string keyset: "abc"   // abc | sym (full mode only); not "layer", which Item owns
    property bool shift: false
    signal typed(string ch)
    signal backspace()
    signal enter()

    readonly property real gap: 12 * u
    readonly property real keyW: (width - gap * 11) / 10
    readonly property real keyH: (height - gap * 3) / 4

    implicitHeight: 600 * u
    onFullChanged: { keyset = "abc"; shift = false }

    function press(ch) {
        if (full && keyset === "abc" && shift) {
            ch = ch.toUpperCase()
            shift = false
        }
        typed(ch)
    }

    component Key: Rectangle {
        id: key
        property string label: ""
        property string value: label
        property bool dark: false
        property real span: 1
        property real labelSize: 54 * kb.u
        signal hit()
        width: kb.keyW * span + kb.gap * (Math.ceil(span) - 1)
        height: kb.keyH
        radius: 10 * kb.u
        border.width: 3 * kb.u
        border.color: "black"
        color: (dark !== area.pressed) ? "black" : "white"
        Text {
            anchors.centerIn: parent
            text: key.label
            font.family: kb.fontFamily
            font.pixelSize: key.labelSize
            color: (key.dark !== area.pressed) ? "white" : "black"
        }
        MouseArea {
            id: area
            anchors.fill: parent
            onClicked: key.value.length > 0 ? kb.press(key.value) : key.hit()
        }
    }

    component LetterRow: Row {
        property string keys: ""
        anchors.horizontalCenter: parent.horizontalCenter
        spacing: kb.gap
        Repeater {
            model: keys.split("")
            Key { label: (kb.full && kb.shift && kb.keyset === "abc") ? modelData.toUpperCase() : modelData; value: modelData }
        }
    }

    Column {
        anchors.centerIn: parent
        spacing: kb.gap

        // --- romaji / letters --------------------------------------------
        LetterRow { keys: kb.keyset === "sym" ? "1234567890" : "qwertyuiop" }
        LetterRow { keys: kb.keyset === "sym" ? "-/:;()&@\"" : "asdfghjkl" }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: kb.gap
            Key {
                visible: kb.full && kb.keyset === "abc"
                label: "⇧"; value: ""; span: 1
                dark: kb.shift
                onHit: kb.shift = !kb.shift
            }
            Repeater {
                model: (kb.keyset === "sym" ? ".,?!'#%+=" : "zxcvbnm").split("")
                Key { label: (kb.full && kb.shift && kb.keyset === "abc") ? modelData.toUpperCase() : modelData; value: modelData }
            }
            Key { visible: kb.keyset === "abc"; label: "-" }
            Key { visible: !kb.full; label: "'" }
        }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: kb.gap
            Key {
                visible: kb.full
                label: kb.keyset === "sym" ? "ABC" : "?123"
                value: ""; span: 2; labelSize: 40 * kb.u
                onHit: { kb.keyset = kb.keyset === "sym" ? "abc" : "sym"; kb.shift = false }
            }
            Key {
                label: "← delete"
                value: ""; span: 2; labelSize: 40 * kb.u
                onHit: kb.backspace()
            }
            Key {
                label: "space"
                value: " "; span: kb.full ? 3 : 4; labelSize: 40 * kb.u
            }
            Key {
                label: kb.enterLabel
                value: ""; span: kb.full ? 2 : 3; labelSize: 44 * kb.u
                dark: true
                opacity: kb.canSubmit ? 1 : 0.35
                onHit: kb.enter()
            }
        }
    }
}
