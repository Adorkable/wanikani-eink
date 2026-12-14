import QtQuick
import net.asivery.AppLoad 1.0
import "romaji.js" as Romaji
import "viewrules.js" as Rules

// WaniKani reviews for reMarkable. A thin view: the Go backend owns the
// session and sends a full description of each screen as JSON.
Rectangle {
    id: root
    color: "white"
    signal close()

    readonly property real u: width / 1404
    readonly property string ff: jp.status === FontLoader.Ready ? jp.name : ""
    readonly property color gray: "#555555"

    property var view: ({ screen: "loading", message: "Starting…", settings: {} })
    property string raw: ""      // typed romaji / English
    property bool waiting: false // an answer is on its way to the backend

    // Frontend-only state
    property string overlay: ""      // "" | settings | token | editor
    property string tokenFrom: ""    // where to go back to from the token screen
    property bool revealed: true     // answer sheet shown (auto-show or Show answer)
    property string editField: ""

    readonly property var settings: view.settings || ({})
    readonly property bool inSession: view.screen === "question" || view.screen === "correct" || view.screen === "wrong"
    readonly property bool isReading: view.ask === "reading"
    readonly property string shown: isReading ? Romaji.toKana(raw, false) : raw
    readonly property var item: view.item || ({ type: "", characters: "", image: "" })

    function unloading() { backend.terminate() }

    function send(type, obj) { backend.sendMessage(type, JSON.stringify(obj || {})) }

    function answerText() {
        var t = raw.trim()
        return isReading ? Romaji.toKana(t, true) : t
    }

    function submit() {
        if (view.screen === "correct") { send(5); return }
        if (raw.trim() === "" || waiting) return
        waiting = true
        send(4, { text: answerText() })
    }

    function typed(ch) {
        if (waiting || view.screen !== "question") return
        raw += ch
        if (settings.lightning && raw.trim() !== "") send(8, { text: answerText() })
    }

    function openToken(from) { tokenFrom = from; overlay = "token" }

    // The paste page runs only while the token screen is open.
    property string prevOverlay: ""
    onOverlayChanged: {
        if (overlay === "token" && prevOverlay !== "token") send(14)
        else if (overlay !== "token" && prevOverlay === "token") send(15)
        prevOverlay = overlay
    }

    FontLoader { id: jp; source: "../fonts/NotoSansJP-Regular.otf" }

    AppLoad {
        id: backend
        objectName: "backend"
        applicationID: "wanikani"
        onMessageReceived: (type, contents) => {
            if (type !== 100) return
            var v = JSON.parse(contents)
            if (Rules.clearsInput(root.view, v, root.waiting))
                root.raw = ""
            var newSheet = Rules.opensSheet(root.view, v)
            if (newSheet)
                root.revealed = !!(v.settings && v.settings.autoShow)
            if (v.screen !== "wrong" && root.overlay === "editor")
                root.overlay = ""
            root.waiting = false
            root.view = v
            if (newSheet) sheet.resetTab()   // after view is set, so ask/details are current
        }
    }

    Component.onCompleted: send(1)

    // ---- Top bar -------------------------------------------------------
    Item {
        id: topBar
        anchors { left: parent.left; right: parent.right; top: parent.top }
        height: 150 * u

        Row {
            anchors { left: parent.left; leftMargin: 40 * u; verticalCenter: parent.verticalCenter }
            spacing: 24 * u
            Btn {
                u: root.u; fontFamily: root.ff; height: 96 * u
                text: root.overlay !== "" ? "Back" : (root.inSession ? "End" : "Close")
                onClicked: {
                    if (root.overlay === "token") root.overlay = root.tokenFrom
                    else if (root.overlay !== "") root.overlay = ""
                    else if (root.inSession) send(7)
                    else root.close()
                }
            }
            Btn {
                visible: root.inSession && root.overlay === ""
                u: root.u; fontFamily: root.ff; height: 96 * u
                text: view.wrappingUp ? "Wrapping up" : "Wrap up"
                primary: !!view.wrappingUp
                onClicked: if (!view.wrappingUp) send(10)
            }
            Btn {
                visible: view.screen === "question" && settings.allowSkip && root.overlay === ""
                u: root.u; fontFamily: root.ff; height: 96 * u
                text: "Skip"
                onClicked: send(9)
            }
        }
        Text {
            anchors { right: parent.right; rightMargin: 40 * u; verticalCenter: parent.verticalCenter }
            font.family: ff; font.pixelSize: 40 * u
            text: {
                var parts = []
                if (root.inSession) parts.push(view.done + " done", view.remaining + " left")
                if (view.pending > 0) parts.push(view.pending + " to send")
                return parts.join("  ·  ")
            }
        }
        Rectangle {
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
            height: 2 * u; color: "black"
        }
    }

    // ---- Simple message screens: loading, error, setup ------------------
    Column {
        visible: view.screen === "loading" || view.screen === "error" || view.screen === "setup"
        anchors.centerIn: parent
        width: parent.width - 240 * u
        spacing: 60 * u

        Text {
            width: parent.width
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.Wrap
            font.family: ff; font.pixelSize: 52 * u
            textFormat: Text.PlainText
            text: view.screen === "setup" ? "Add your WaniKani API token" : (view.message || "")
        }
        Text {
            visible: view.screen === "setup"
            width: parent.width
            wrapMode: Text.Wrap
            font.family: ff; font.pixelSize: 38 * u
            color: gray
            lineHeight: 1.3
            text: "On wanikani.com, open Settings → API Tokens and create a token with the permissions "
                + "reviews:create, study_materials:create and study_materials:update. "
                + "Then tap Enter token below."
        }
        Row {
            visible: view.screen !== "loading"
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: 40 * u
            Btn {
                u: root.u; fontFamily: root.ff
                primary: view.screen === "setup" || (view.message || "").indexOf("API token") >= 0
                text: view.screen === "setup" ? "Enter token" : "Change token"
                onClicked: root.openToken("")
            }
            Btn {
                u: root.u; fontFamily: root.ff
                text: "Try again"
                onClicked: send(2)
            }
        }
    }

    // ---- Home -----------------------------------------------------------
    Column {
        visible: view.screen === "home"
        anchors.centerIn: parent
        spacing: 50 * u

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            font.family: ff; font.pixelSize: 260 * u
            text: view.available !== undefined ? view.available : ""
        }
        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            font.family: ff; font.pixelSize: 52 * u
            text: view.available === 1 ? "review available" : "reviews available"
        }
        Item { width: 1; height: 40 * u }
        Btn {
            anchors.horizontalCenter: parent.horizontalCenter
            visible: view.available > 0
            u: root.u; fontFamily: root.ff
            primary: true
            width: 600 * u; height: 140 * u; fontSize: 56 * u
            text: "Start reviews"
            onClicked: send(3)
        }
        Btn {
            anchors.horizontalCenter: parent.horizontalCenter
            u: root.u; fontFamily: root.ff
            width: 600 * u
            text: "Refresh"
            onClicked: send(2)
        }
        Btn {
            anchors.horizontalCenter: parent.horizontalCenter
            u: root.u; fontFamily: root.ff
            width: 600 * u
            text: "Settings"
            onClicked: root.overlay = "settings"
        }
    }

    // ---- The card: question / correct / wrong ---------------------------
    Item {
        id: card
        visible: root.inSession
        anchors { left: parent.left; right: parent.right; top: topBar.bottom }
        height: 620 * u

        Text {
            anchors { top: parent.top; topMargin: 30 * u; horizontalCenter: parent.horizontalCenter }
            font.family: ff; font.pixelSize: 38 * u
            color: gray
            text: item.type
        }
        Text {
            anchors.centerIn: parent
            anchors.verticalCenterOffset: 20 * u
            visible: item.characters !== ""
            font.family: ff
            font.pixelSize: Math.min(300 * u, (root.width - 160 * u) / Math.max(1, item.characters.length))
            text: item.characters
        }
        Image {
            anchors.centerIn: parent
            anchors.verticalCenterOffset: 20 * u
            visible: item.characters === "" && item.image !== ""
            source: item.image || ""
            width: 300 * u; height: 300 * u
            sourceSize.width: 300 * u; sourceSize.height: 300 * u
            fillMode: Image.PreserveAspectFit
            smooth: true
        }
        Text {
            anchors.centerIn: parent
            visible: item.characters === "" && (!item.image || item.image === "")
            font.family: ff; font.pixelSize: 44 * u
            color: gray
            text: "(radical image unavailable)"
        }
    }

    // Prompt band: black for reading, outlined white for meaning.
    Rectangle {
        id: band
        visible: card.visible
        anchors { left: parent.left; right: parent.right; top: card.bottom }
        height: 130 * u
        readonly property var look: Rules.bandStyle(item.type, view.ask)
        color: look.fill
        border.width: look.outline ? 3 * u : 0
        border.color: "black"
        Text {
            anchors.centerIn: parent
            font.family: ff; font.pixelSize: 56 * u
            color: band.look.text
            text: (item.type || "") + " " + (isReading ? "Reading" : "Meaning")
        }
    }

    // ---- Question and correct: answer line, notice, keyboard -------------
    Item {
        visible: view.screen === "question" || view.screen === "correct"
        anchors { left: parent.left; right: parent.right; top: band.bottom; bottom: parent.bottom }

        Rectangle {
            id: answerBox
            anchors { left: parent.left; right: parent.right; top: parent.top
                      leftMargin: 60 * u; rightMargin: 60 * u; topMargin: 50 * u }
            height: 170 * u
            border.width: (view.screen === "correct" ? 6 : 3) * u; border.color: "black"
            radius: 10 * u
            Text {
                anchors.centerIn: parent
                width: parent.width - 60 * u
                horizontalAlignment: Text.AlignHCenter
                elide: Text.ElideLeft
                textFormat: Text.PlainText
                font.family: ff; font.pixelSize: 80 * u
                color: view.screen !== "correct" && shown === "" ? "#999999" : "black"
                text: view.screen === "correct" ? "✓  " + (view.given || "")
                    : (shown === "" ? (isReading ? "答え" : "answer") : shown)
            }
        }
        Text {
            id: notice
            anchors { left: parent.left; right: parent.right; top: answerBox.bottom; topMargin: 30 * u }
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.Wrap
            textFormat: Text.PlainText
            font.family: ff; font.pixelSize: 40 * u
            color: view.notice ? "black" : gray
            text: view.screen === "correct" ? (view.notice || "Correct") : view.notice ? view.notice
                : (view.last ? "✓  " + view.last.characters + "   " + view.last.answer : "")
        }
        Keyboard {
            objectName: "kbd"
            anchors { left: parent.left; right: parent.right; bottom: parent.bottom
                      leftMargin: 24 * u; rightMargin: 24 * u; bottomMargin: 30 * u }
            height: 600 * u
            u: root.u; fontFamily: root.ff
            enterLabel: view.screen === "correct" ? "Next" : "Enter"
            canSubmit: view.screen === "correct" || (raw.trim() !== "" && !waiting)
            onTyped: (ch) => root.typed(ch)
            onBackspace: { if (!waiting && view.screen === "question") root.raw = Romaji.backspace(root.raw, isReading) }
            onEnter: submit()
        }
    }

    // ---- Wrong answer: the answer sheet ---------------------------------
    AnswerSheet {
        id: sheet
        visible: view.screen === "wrong"
        anchors { left: parent.left; right: parent.right; top: band.bottom; bottom: parent.bottom }
        u: root.u; ff: root.ff
        details: view.details || null
        ask: view.ask || "meaning"
        given: view.wrong ? view.wrong.given : ""
        revealed: root.revealed
        allowUndo: !!settings.allowUndo
        onNext: send(5)
        onUndo: send(6)
        onReveal: root.revealed = true
        onEditField: (field, current) => {
            root.editField = field
            editor.text = field === "synonyms" ? "" : current
            root.overlay = "editor"
        }
    }

    // ---- Done -----------------------------------------------------------
    Column {
        visible: view.screen === "done"
        anchors { left: parent.left; right: parent.right; top: topBar.bottom; topMargin: 100 * u
                  leftMargin: 100 * u; rightMargin: 100 * u }
        spacing: 40 * u
        readonly property var sum: view.summary || ({ reviewed: 0, correctPct: 0, missed: [] })

        Text {
            font.family: ff; font.pixelSize: 80 * u
            text: "Session complete"
        }
        Text {
            font.family: ff; font.pixelSize: 48 * u
            color: gray
            text: parent.sum.reviewed + " reviewed   ·   " + parent.sum.correctPct + "% correct"
        }
        Rectangle { width: parent.width; height: 2 * u; color: "black"; visible: parent.sum.missed.length > 0 }
        Text {
            visible: parent.sum.missed.length > 0
            font.family: ff; font.pixelSize: 44 * u
            text: "To look at again"
        }
        Repeater {
            model: (view.summary ? view.summary.missed : []).slice(0, 10)
            Row {
                spacing: 50 * u
                Item {
                    width: 300 * u; height: 80 * u
                    Text {
                        anchors.verticalCenter: parent.verticalCenter
                        visible: modelData.characters !== ""
                        font.family: ff; font.pixelSize: 64 * u
                        text: modelData.characters
                    }
                    Image {
                        anchors.verticalCenter: parent.verticalCenter
                        visible: modelData.characters === ""
                        source: modelData.image || ""
                        width: 70 * u; height: 70 * u
                        sourceSize.width: 70 * u; sourceSize.height: 70 * u
                    }
                }
                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    font.family: ff; font.pixelSize: 40 * u
                    textFormat: Text.PlainText
                    text: modelData.meaning +(modelData.reading ? "   " + modelData.reading : "")
                }
            }
        }
        Text {
            visible: (view.summary ? view.summary.missed.length : 0) > 10
            font.family: ff; font.pixelSize: 40 * u
            color: gray
            text: "and " + ((view.summary ? view.summary.missed.length : 0) - 10) + " more"
        }
    }
    Btn {
        visible: view.screen === "done"
        anchors { horizontalCenter: parent.horizontalCenter; bottom: parent.bottom; bottomMargin: 120 * u }
        u: root.u; fontFamily: root.ff
        primary: true
        width: 600 * u; height: 140 * u
        text: "Back to start"
        onClicked: send(7)
    }

    // ---- Overlays -------------------------------------------------------
    SettingsScreen {
        visible: root.overlay === "settings"
        anchors { left: parent.left; right: parent.right; top: topBar.bottom; bottom: parent.bottom }
        u: root.u; ff: root.ff
        settings: root.settings
        version: view.version || ""
        onChanged: (s) => send(11, s)
        onToken: root.openToken("settings")
    }

    TokenEntry {
        visible: root.overlay === "token"
        anchors { left: parent.left; right: parent.right; top: topBar.bottom; bottom: parent.bottom }
        u: root.u; ff: root.ff
        hint: view.tokenHint || ""
        status: root.overlay === "token" ? (view.tokenStatus || "") : ""
        page: root.overlay === "token" ? (view.tokenPage || null) : null
        onSubmit: (token) => send(13, { token: token })
        onClose: root.overlay = root.tokenFrom
    }

    Editor {
        id: editor
        visible: root.overlay === "editor"
        anchors { left: parent.left; right: parent.right; top: topBar.bottom; bottom: parent.bottom }
        u: root.u; ff: root.ff
        field: root.editField
        synonyms: (view.details && view.details.meaning) ? view.details.meaning.synonyms : []
        onSave: (field, text) => {
            send(12, { field: field, text: text })
            if (field === "meaning_note" || field === "reading_note") root.overlay = ""
        }
        onCancel: root.overlay = ""
    }

    // ---- One-line notice ------------------------------------------------
    Rectangle {
        visible: !!view.toast
        anchors { left: parent.left; right: parent.right; top: topBar.bottom }
        height: toastText.implicitHeight + 40 * u
        color: "black"
        Text {
            id: toastText
            anchors { left: parent.left; right: parent.right; verticalCenter: parent.verticalCenter
                      leftMargin: 40 * u; rightMargin: 40 * u }
            wrapMode: Text.Wrap
            font.family: ff; font.pixelSize: 36 * u
            color: "white"
            text: view.toast || ""
        }
    }
}
