import QtQuick

// Edits a note, or the synonym list, with the full keyboard.
// Text is only added or deleted at the end.
Rectangle {
    id: ed
    objectName: "editor"
    color: "white"

    property string field: ""        // meaning_note | reading_note | synonyms
    property string text: ""
    property var synonyms: []
    property real u: 1
    property string ff: ""
    readonly property bool isSynonyms: field === "synonyms"
    signal save(string field, string text)
    signal cancel()

    readonly property string title: field === "meaning_note" ? "Meaning note"
        : field === "reading_note" ? "Reading note" : "Synonyms"

    function submit() {
        if (isSynonyms) {
            if (text.trim() === "") return
            save("add_synonym", text.trim())
            text = ""
        } else {
            save(field, text)
        }
    }

    Rectangle {
        anchors { left: parent.left; right: parent.right; top: parent.top }
        height: 3 * u; color: "black"
    }

    Item {
        id: head
        anchors { left: parent.left; right: parent.right; top: parent.top
                  leftMargin: 50 * u; rightMargin: 50 * u; topMargin: 30 * u }
        height: 110 * u
        Text {
            anchors { left: parent.left; verticalCenter: parent.verticalCenter }
            font.family: ff; font.pixelSize: 56 * u
            text: ed.title
        }
        Row {
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            spacing: 30 * u
            Btn {
                u: ed.u; fontFamily: ed.ff; height: 100 * u
                text: ed.isSynonyms ? "Done" : "Cancel"
                // Done also adds a synonym that was typed but not yet added,
                // so it is not silently thrown away.
                onClicked: { if (ed.isSynonyms) ed.submit(); ed.cancel() }
            }
            Btn {
                visible: !ed.isSynonyms
                u: ed.u; fontFamily: ed.ff; height: 100 * u; primary: true
                text: "Save"
                onClicked: ed.submit()
            }
        }
    }

    // Synonym list: tap × to remove.
    Flow {
        id: synList
        visible: ed.isSynonyms
        anchors { left: parent.left; right: parent.right; top: head.bottom
                  leftMargin: 50 * u; rightMargin: 50 * u; topMargin: 30 * u }
        spacing: 20 * u
        Repeater {
            model: ed.synonyms
            Rectangle {
                width: synText.implicitWidth + 130 * ed.u; height: 84 * ed.u
                radius: 8 * ed.u
                border.width: 2 * ed.u; border.color: "black"
                Text {
                    id: synText
                    anchors { left: parent.left; leftMargin: 24 * ed.u; verticalCenter: parent.verticalCenter }
                    font.family: ed.ff; font.pixelSize: 40 * ed.u
                    textFormat: Text.PlainText
                    text: modelData
                }
                Text {
                    anchors { right: parent.right; rightMargin: 24 * ed.u; verticalCenter: parent.verticalCenter }
                    font.family: ed.ff; font.pixelSize: 44 * ed.u
                    text: "×"
                }
                MouseArea { anchors.fill: parent; onClicked: ed.save("remove_synonym", modelData) }
            }
        }
        Text {
            visible: ed.synonyms.length === 0
            font.family: ed.ff; font.pixelSize: 38 * ed.u; color: "#555555"
            text: "No synonyms yet."
        }
    }

    // The text being written.
    Rectangle {
        id: box
        // Explicit height: a conditional bottom anchor does not let go when switching to synonyms.
        anchors { left: parent.left; right: parent.right; top: ed.isSynonyms ? synList.bottom : head.bottom
                  leftMargin: 50 * u; rightMargin: 50 * u; topMargin: 30 * u }
        height: ed.isSynonyms ? 130 * u : Math.max(130 * u, kb.y - y - 30 * u)
        border.width: 3 * u; border.color: "black"
        radius: 10 * u
        clip: true
        Text {
            anchors { fill: parent; margins: 24 * u }
            wrapMode: Text.Wrap
            verticalAlignment: ed.isSynonyms ? Text.AlignVCenter : Text.AlignTop
            font.family: ff; font.pixelSize: 44 * u
            textFormat: Text.PlainText
            color: ed.text === "" ? "#999999" : "black"
            text: ed.text === "" ? (ed.isSynonyms ? "type a synonym, then tap Add" : "write your note") : ed.text + "▏"
        }
    }

    Keyboard {
        id: kb
        objectName: "editorKeyboard"
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom
                  leftMargin: 24 * u; rightMargin: 24 * u; bottomMargin: 30 * u }
        height: 600 * u
        u: ed.u; fontFamily: ed.ff
        full: true
        enterLabel: ed.isSynonyms ? "Add" : "Save"
        canSubmit: ed.isSynonyms ? ed.text.trim() !== "" : true
        onTyped: (ch) => ed.text += ch
        onBackspace: ed.text = ed.text.slice(0, -1)
        onEnter: ed.submit()
    }
}
