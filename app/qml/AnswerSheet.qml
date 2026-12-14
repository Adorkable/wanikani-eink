import QtQuick

// The answer sheet shown after a wrong answer: tabs, one group at a time.
// No scrolling: long text steps down a font size, the rest is clipped.
Rectangle {
    id: sheet
    objectName: "sheet"
    color: "white"

    property var details: null
    property string ask: "meaning"
    property string given: ""
    property bool revealed: true
    property bool allowUndo: true
    property real u: 1
    property string ff: ""
    readonly property color gray: "#555555"

    property string tab: "meaning"
    signal next()
    signal undo()
    signal reveal()
    signal editField(string field, string current)

    readonly property var tabs: {
        var t = []
        if (!details) return t
        if (details.reading) t.push({ key: "reading", label: "Reading" })
        t.push({ key: "meaning", label: "Meaning" })
        if (details.components) t.push({ key: "components", label: details.componentsLabel || "Kanji" })
        if (details.sentences) t.push({ key: "sentences", label: "Sentences" })
        if (details.stats) t.push({ key: "stats", label: "Stats" })
        return t
    }

    // Main.qml calls resetTab() whenever a new wrong view arrives.
    function resetTab() {
        more = false
        tab = (ask === "reading" && details && details.reading) ? "reading" : "meaning"
    }
    onDetailsChanged: if (!tabs.some(function (t) { return t.key === tab })) resetTab()
    Component.onCompleted: resetTab()

    // "more": the mnemonic gets the whole tab area.
    property bool more: false
    onTabChanged: more = false
    readonly property bool canMore: more || (tab === "reading" && rLong.truncated) || (tab === "meaning" && mLong.truncated)

    // Raw text for the editor (notes come escaped for StyledText).
    function rawNote(s) {
        return (s || "").replace(/<br>/g, "\n").replace(/&lt;/g, "<").replace(/&gt;/g, ">")
            .replace(/&quot;/g, "\"").replace(/&apos;/g, "'").replace(/&amp;/g, "&")
    }

    Rectangle {
        anchors { left: parent.left; right: parent.right; top: parent.top }
        height: 3 * u; color: "black"
    }

    // What you typed, struck through.
    Row {
        id: given_
        anchors { left: parent.left; top: parent.top; leftMargin: 50 * u; topMargin: 30 * u }
        spacing: 24 * u
        Text { font.family: ff; font.pixelSize: 56 * u; text: "×" }   // ✗ is not in Noto Sans JP
        Text {
            font.family: ff; font.pixelSize: 56 * u; font.strikeout: true
            textFormat: Text.PlainText
            text: sheet.given
        }
    }

    // Not revealed: just the cross and a way to see the answer.
    Btn {
        visible: !sheet.revealed
        anchors { horizontalCenter: parent.horizontalCenter; top: given_.bottom; topMargin: 120 * u }
        u: sheet.u; fontFamily: sheet.ff
        width: 520 * u; height: 140 * u
        text: "Show answer"
        onClicked: sheet.reveal()
    }

    // Tabs
    Row {
        id: tabRow
        visible: sheet.revealed
        anchors { left: parent.left; right: parent.right; top: given_.bottom
                  leftMargin: 40 * u; rightMargin: 40 * u; topMargin: 24 * u }
        Repeater {
            model: sheet.tabs
            Rectangle {
                readonly property bool on: sheet.tab === modelData.key
                width: tabRow.width / Math.max(1, sheet.tabs.length)
                height: 90 * u
                border.width: 3 * u; border.color: "black"
                color: on ? "black" : "white"
                Text {
                    anchors.centerIn: parent
                    font.family: ff; font.pixelSize: 36 * u
                    color: parent.on ? "white" : "black"
                    text: modelData.label
                }
                MouseArea { anchors.fill: parent; onClicked: sheet.tab = modelData.key }
            }
        }
    }

    // Tab content
    Item {
        id: content
        visible: sheet.revealed && sheet.details !== null
        clip: true
        anchors { left: parent.left; right: parent.right; top: tabRow.bottom; bottom: buttons.top
                  leftMargin: 50 * u; rightMargin: 50 * u; topMargin: 30 * u; bottomMargin: 20 * u }

        // Reading and Meaning: header on top, the note row pinned at the
        // bottom (its Edit button must always be reachable), and the mnemonic
        // and hint shrink to fit between them. If they still don't fit,
        // "more ›" gives them the whole tab.

        // Reading
        Item {
            anchors.fill: parent
            visible: sheet.tab === "reading" && !!(sheet.details && sheet.details.reading)
            readonly property var r: (sheet.details && sheet.details.reading) || ({ readings: [], mnemonic: "", hint: "", note: "" })
            Text {
                id: rHead
                visible: !sheet.more
                anchors { left: parent.left; right: parent.right; top: parent.top }
                wrapMode: Text.Wrap
                font.family: ff; font.pixelSize: 76 * u
                textFormat: Text.PlainText
                text: parent.r.readings.join("、")
            }
            LongText {
                id: rLong
                anchors { left: parent.left; right: parent.right
                          top: sheet.more ? parent.top : rHead.bottom; topMargin: sheet.more ? 0 : 16 * sheet.u
                          bottom: sheet.more ? parent.bottom : rNote.top; bottomMargin: sheet.more ? 0 : 16 * sheet.u }
                body: parent.r.mnemonic; hint: parent.r.hint
            }
            NoteRow {
                id: rNote
                visible: !sheet.more
                anchors.bottom: parent.bottom
                label: "Your note"; note: parent.r.note; field: "reading_note"
            }
        }

        // Meaning
        Item {
            anchors.fill: parent
            visible: sheet.tab === "meaning"
            readonly property var m: (sheet.details && sheet.details.meaning) || ({ meanings: [], synonyms: [], partsOfSpeech: [], mnemonic: "", hint: "", note: "" })
            Column {
                id: mHead
                visible: !sheet.more
                anchors { left: parent.left; right: parent.right; top: parent.top }
                spacing: 16 * sheet.u
                Text {
                    width: parent.width; wrapMode: Text.Wrap
                    font.family: ff; font.pixelSize: 64 * u
                    textFormat: Text.PlainText
                    text: parent.parent.m.meanings.join(", ")
                }
                Row {
                    spacing: 24 * u
                    visible: parent.parent.m.synonyms.length > 0 || !!(sheet.details && sheet.details.canEdit)
                    Text {
                        width: Math.min(implicitWidth, mHead.width - 150 * sheet.u)
                        wrapMode: Text.Wrap
                        font.family: ff; font.pixelSize: 36 * u
                        textFormat: Text.PlainText
                        text: {
                            var m = mHead.parent.m
                            var s = "Synonyms: " + (m.synonyms.length ? m.synonyms.join(", ") : "none")
                            return m.partsOfSpeech.length ? s + "   ·   " + m.partsOfSpeech.join(", ") : s
                        }
                    }
                    EditMark { field: "synonyms"; current: "" }
                }
            }
            LongText {
                id: mLong
                anchors { left: parent.left; right: parent.right
                          top: sheet.more ? parent.top : mHead.bottom; topMargin: sheet.more ? 0 : 16 * sheet.u
                          bottom: sheet.more ? parent.bottom : mNote.top; bottomMargin: sheet.more ? 0 : 16 * sheet.u }
                body: parent.m.mnemonic; hint: parent.m.hint
            }
            NoteRow {
                id: mNote
                visible: !sheet.more
                anchors.bottom: parent.bottom
                label: "Your note"; note: parent.m.note; field: "meaning_note"
            }
        }

        // Kanji / Radicals
        Column {
            visible: sheet.tab === "components"
            width: parent.width
            spacing: 30 * u
            Repeater {
                model: (sheet.details && sheet.details.components) || []
                Row {
                    spacing: 50 * u
                    Item {
                        width: 170 * u; height: 140 * u
                        Text {
                            anchors.centerIn: parent
                            visible: modelData.characters !== ""
                            font.family: ff; font.pixelSize: 120 * u
                            text: modelData.characters
                        }
                        Image {
                            anchors.centerIn: parent
                            visible: modelData.characters === ""
                            source: modelData.image || ""
                            width: 110 * u; height: 110 * u
                            sourceSize.width: 110 * u; sourceSize.height: 110 * u
                        }
                    }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        spacing: 6 * u
                        Text { font.family: ff; font.pixelSize: 46 * u; textFormat: Text.PlainText; text: modelData.meaning }
                        Text {
                            visible: !!modelData.reading
                            font.family: ff; font.pixelSize: 40 * u; color: sheet.gray
                            textFormat: Text.PlainText
                            text: modelData.reading || ""
                        }
                    }
                }
            }
        }

        // Sentences
        Column {
            visible: sheet.tab === "sentences"
            width: parent.width
            spacing: 34 * u
            Repeater {
                model: (sheet.details && sheet.details.sentences) || []
                Column {
                    width: content.width
                    spacing: 8 * u
                    Text { width: parent.width; wrapMode: Text.Wrap; font.family: ff; font.pixelSize: 44 * u; textFormat: Text.PlainText; text: modelData.ja }
                    Text { width: parent.width; wrapMode: Text.Wrap; font.family: ff; font.pixelSize: 34 * u; color: sheet.gray; textFormat: Text.PlainText; text: modelData.en }
                }
            }
        }

        // Stats
        Column {
            visible: sheet.tab === "stats"
            width: parent.width
            spacing: 26 * u
            readonly property var s: (sheet.details && sheet.details.stats) || ({ stage: "", meaningPct: -1, readingPct: -1, meaningStreak: 0, readingStreak: 0 })
            function pct(p) { return p < 0 ? "no answers yet" : p + "% correct" }
            StatRow { label: "SRS stage"; value: parent.s.stage || "—" }
            StatRow { label: "Meaning"; value: parent.pct(parent.s.meaningPct) + ",  streak " + parent.s.meaningStreak }
            StatRow {
                visible: sheet.details && sheet.details.reading
                label: "Reading"; value: parent.pct(parent.s.readingPct) + ",  streak " + parent.s.readingStreak
            }
        }
    }

    // Mnemonic plus hint. Shrinks to fit (down to a readable minimum); past
    // that the last line is elided and `truncated` turns on the more › button.
    component LongText: Text {
        property string body
        property string hint
        wrapMode: Text.Wrap
        textFormat: Text.StyledText
        font.family: sheet.ff
        font.pixelSize: 38 * sheet.u
        fontSizeMode: Text.Fit
        minimumPixelSize: (sheet.more ? 28 : 31) * sheet.u
        lineHeight: 1.15
        elide: Text.ElideRight
        text: body + (hint ? "<br><font color=\"#555555\">Hint: " + hint + "</font>" : "")
    }

    component StatRow: Row {
        property string label
        property string value
        spacing: 30 * sheet.u
        Text { width: 300 * sheet.u; font.family: sheet.ff; font.pixelSize: 40 * sheet.u; color: sheet.gray; text: label }
        Text { font.family: sheet.ff; font.pixelSize: 44 * sheet.u; text: value }
    }

    component EditMark: Rectangle {
        property string field
        property string current
        visible: sheet.details && sheet.details.canEdit
        width: 120 * sheet.u; height: 64 * sheet.u
        radius: 8 * sheet.u
        border.width: 2 * sheet.u; border.color: "black"
        color: em.pressed ? "black" : "white"
        Text {
            anchors.centerIn: parent
            font.family: sheet.ff; font.pixelSize: 32 * sheet.u
            color: em.pressed ? "white" : "black"
            text: "Edit"
        }
        MouseArea { id: em; anchors.fill: parent; onClicked: sheet.editField(parent.field, parent.current) }
    }

    component NoteRow: Row {
        property string label
        property string note
        property string field
        spacing: 24 * sheet.u
        width: content.width
        Text {
            width: parent.width - 150 * sheet.u
            wrapMode: Text.Wrap
            textFormat: Text.StyledText
            font.family: sheet.ff; font.pixelSize: 34 * sheet.u
            color: note ? "black" : sheet.gray
            text: label + ":  " + (note ? note : "none")
        }
        EditMark { field: parent.field; current: sheet.rawNote(parent.note) }
    }

    // Undo / Next
    Item {
        id: buttons
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom
                  leftMargin: 50 * u; rightMargin: 50 * u; bottomMargin: 40 * u }
        height: 140 * u
        Btn {
            visible: sheet.allowUndo
            anchors { left: parent.left; verticalCenter: parent.verticalCenter }
            u: sheet.u; fontFamily: sheet.ff
            width: 420 * u; height: 130 * u
            text: "Undo — typo"
            onClicked: sheet.undo()
        }
        Btn {
            visible: sheet.revealed && sheet.canMore
            anchors { horizontalCenter: parent.horizontalCenter; verticalCenter: parent.verticalCenter }
            u: sheet.u; fontFamily: sheet.ff
            width: 300 * u; height: 110 * u
            text: sheet.more ? "‹ less" : "more ›"
            onClicked: sheet.more = !sheet.more
        }
        Btn {
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            u: sheet.u; fontFamily: sheet.ff
            primary: true
            width: 420 * u; height: 130 * u; fontSize: 50 * u
            text: "Next →"
            onClicked: sheet.next()
        }
    }
}
