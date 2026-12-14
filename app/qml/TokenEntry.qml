import QtQuick

// Enter a new WaniKani API token. The backend checks it before saving.
Rectangle {
    id: te
    objectName: "tokenEntry"
    color: "white"

    property string hint: ""     // "…abcd", the current token's end
    property string status: ""   // checking | saved | rejected | network
    property string text: ""
    property real u: 1
    property string ff: ""
    readonly property color gray: "#555555"
    signal submit(string token)
    signal close()

    // The backend's status lingers in later views, so only act on (and show)
    // a status that answers a token sent from this screen since it opened.
    property bool sent: false
    property var page: null          // paste page: { urls, port, code, used }
    readonly property string shownStatus: (sent || (page && page.used)) ? status : ""
    onVisibleChanged: if (!visible) { sent = false; text = "" }
    onShownStatusChanged: if (shownStatus === "saved") { sent = false; text = ""; close() }

    Column {
        anchors { left: parent.left; right: parent.right; top: parent.top
                  leftMargin: 60 * u; rightMargin: 60 * u; topMargin: 40 * u }
        spacing: 30 * u

        Item {
            width: parent.width; height: 110 * u
            Text {
                anchors { left: parent.left; verticalCenter: parent.verticalCenter }
                font.family: te.ff; font.pixelSize: 60 * te.u
                text: "API token"
            }
            Btn {
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                u: te.u; fontFamily: te.ff; height: 100 * te.u
                text: "Cancel"
                onClicked: { te.text = ""; te.close() }
            }
        }
        Text {
            width: parent.width; wrapMode: Text.Wrap
            font.family: te.ff; font.pixelSize: 36 * te.u; color: te.gray; lineHeight: 1.25
            text: (te.hint ? "Current token ends in " + te.hint.replace("…", "") + ". " : "")
                + "Create a token on wanikani.com → Settings → API Tokens with the permissions "
                + "reviews:create, study_materials:create and study_materials:update, then type it here."
        }
        Rectangle {
            width: parent.width; height: 150 * te.u
            border.width: 3 * te.u; border.color: "black"
            radius: 10 * te.u
            Text {
                anchors { fill: parent; margins: 24 * te.u }
                verticalAlignment: Text.AlignVCenter
                elide: Text.ElideLeft
                font.family: te.ff; font.pixelSize: 44 * te.u
                color: te.text === "" ? "#999999" : "black"
                text: te.text === "" ? "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" : te.text + "▏"
            }
        }
        Text {
            width: parent.width; wrapMode: Text.Wrap
            font.family: te.ff; font.pixelSize: 40 * te.u
            text: te.shownStatus === "checking" ? "Checking with WaniKani…"
                : te.shownStatus === "rejected" ? "WaniKani rejected this token. Your old token is still in use."
                : te.shownStatus === "network" ? "Couldn't reach WaniKani. Is wifi on?"
                : (te.text.length > 0 ? te.text.length + " characters (a token has 36)" : "")
        }
        // Paste from a computer instead of typing.
        Rectangle {
            visible: !!te.page && te.page.urls.length > 0
            width: parent.width
            height: pasteCol.implicitHeight + 50 * te.u
            border.width: 2 * te.u; border.color: "black"
            radius: 10 * te.u
            Column {
                id: pasteCol
                anchors { left: parent.left; right: parent.right; top: parent.top; margins: 25 * te.u }
                spacing: 12 * te.u
                Text {
                    width: parent.width; wrapMode: Text.Wrap
                    font.family: te.ff; font.pixelSize: 36 * te.u
                    text: "Or paste it from your computer: open"
                }
                Repeater {
                    model: te.page ? te.page.urls : []
                    Text {
                        width: pasteCol.width; wrapMode: Text.Wrap
                        font.family: te.ff; font.pixelSize: 44 * te.u
                        textFormat: Text.PlainText
                        text: modelData + (modelData.indexOf("//10.11.99.") >= 0 ? "   (USB cable)" : "   (wifi)")
                    }
                }
                Text {
                    width: parent.width; wrapMode: Text.Wrap
                    font.family: te.ff; font.pixelSize: 36 * te.u
                    text: "and enter the code  <b>" + (te.page ? te.page.code : "") + "</b>"
                    textFormat: Text.StyledText
                }
            }
        }
    }

    Keyboard {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom
                  leftMargin: 24 * te.u; rightMargin: 24 * te.u; bottomMargin: 30 * te.u }
        height: 600 * te.u
        u: te.u; fontFamily: te.ff
        full: true
        enterLabel: "Save"
        canSubmit: te.text.trim().length > 0 && te.shownStatus !== "checking"
        onTyped: (ch) => te.text += ch
        onBackspace: te.text = te.text.slice(0, -1)
        onEnter: if (canSubmit) { te.sent = true; te.submit(te.text.trim()) }
    }
}
