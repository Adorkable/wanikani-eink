import QtQuick

// PC stand-in for AppLoad's QML element. On "hello" it replies with the view
// JSON that preview.py put in the context property mockView.
Item {
    property string applicationID: ""
    signal messageReceived(int type, string contents)

    function sendMessage(type, contents) {
        console.log("sendMessage", type, contents)
        if (type === 1 && typeof mockView !== "undefined")
            Qt.callLater(() => messageReceived(100, mockView))
    }
    // preview.py: deliver a later view, as the backend would.
    function deliver(json) { messageReceived(100, json) }
    function terminate() {}
}
