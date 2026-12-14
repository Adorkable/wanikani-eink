import QtQuick

// Flow options. Opened from Home only; every change is saved at once.
Rectangle {
    id: ss
    objectName: "settingsScreen"
    color: "white"

    property var settings: ({})
    property string version: ""
    property real u: 1
    property string ff: ""
    signal changed(var settings)
    signal token()

    function set(key, value) {
        var s = JSON.parse(JSON.stringify(settings))
        s[key] = value
        changed(s)
    }

    Column {
        anchors { left: parent.left; right: parent.right; top: parent.top
                  leftMargin: 70 * u; rightMargin: 70 * u; topMargin: 30 * u }
        spacing: 0

        Text {
            font.family: ss.ff; font.pixelSize: 64 * ss.u
            text: "Settings"
            bottomPadding: 20 * ss.u
        }
        Text {
            font.family: ss.ff; font.pixelSize: 34 * ss.u; color: "#555555"
            text: "Answering"
            topPadding: 10 * ss.u
        }
        Repeater {
            model: [
                { key: "lightning", label: "Lightning mode" },
                { key: "confirmCorrect", label: "Confirm correct answers" },
                { key: "autoShow", label: "Show answer when wrong" },
                { key: "exactMatch", label: "Exact match only" },
                { key: "allowUndo", label: "Allow Undo" },
                { key: "allowSkip", label: "Allow Skip" }
            ]
            Toggle {
                width: parent.width
                u: ss.u; fontFamily: ss.ff
                label: modelData.label
                checked: !!ss.settings[modelData.key]
                onToggled: (v) => ss.set(modelData.key, v)
            }
        }
        Text {
            font.family: ss.ff; font.pixelSize: 34 * ss.u; color: "#555555"
            text: "Answer sheet tabs"
            topPadding: 40 * ss.u
        }
        Repeater {
            model: [
                { key: "tabKanji", label: "Kanji / Radicals" },
                { key: "tabSentences", label: "Sentences" },
                { key: "tabStats", label: "Stats" }
            ]
            Toggle {
                width: parent.width
                u: ss.u; fontFamily: ss.ff
                label: modelData.label
                checked: !!ss.settings[modelData.key]
                onToggled: (v) => ss.set(modelData.key, v)
            }
        }
        Item { width: 1; height: 40 * ss.u }
        Rectangle {
            width: parent.width; height: 120 * ss.u
            border.width: 3 * ss.u; border.color: "black"; radius: 10 * ss.u
            color: tk.pressed ? "black" : "white"
            Text {
                anchors { left: parent.left; leftMargin: 30 * ss.u; verticalCenter: parent.verticalCenter }
                font.family: ss.ff; font.pixelSize: 44 * ss.u
                color: tk.pressed ? "white" : "black"
                text: "API token"
            }
            Text {
                anchors { right: parent.right; rightMargin: 30 * ss.u; verticalCenter: parent.verticalCenter }
                font.family: ss.ff; font.pixelSize: 44 * ss.u
                color: tk.pressed ? "white" : "black"
                text: "›"
            }
            MouseArea { id: tk; anchors.fill: parent; onClicked: ss.token() }
        }
    }

    Text {
        objectName: "settingsVersion"
        visible: ss.version !== ""
        anchors { bottom: parent.bottom; horizontalCenter: parent.horizontalCenter; bottomMargin: 30 * ss.u }
        font.family: ss.ff; font.pixelSize: 26 * ss.u; color: "#888888"
        text: "Version " + ss.version
    }
}
