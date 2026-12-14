import QtQuick

// A labelled On/Off pair; the selected box is black.
Item {
    id: tg
    property string label: ""
    property bool checked: false
    property real u: 1
    property string fontFamily: ""
    signal toggled(bool value)

    height: 112 * u

    Text {
        anchors { left: parent.left; verticalCenter: parent.verticalCenter }
        font.family: tg.fontFamily; font.pixelSize: 44 * tg.u
        text: tg.label
    }
    Row {
        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
        spacing: 0
        Repeater {
            model: [true, false]
            Rectangle {
                readonly property bool on: modelData === tg.checked
                width: 150 * tg.u; height: 84 * tg.u
                border.width: 3 * tg.u; border.color: "black"
                color: on ? "black" : "white"
                Text {
                    anchors.centerIn: parent
                    font.family: tg.fontFamily; font.pixelSize: 38 * tg.u
                    color: parent.on ? "white" : "black"
                    text: modelData ? "On" : "Off"
                }
                MouseArea {
                    anchors.fill: parent
                    onClicked: if (modelData !== tg.checked) tg.toggled(modelData)
                }
            }
        }
    }
    Rectangle {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        height: 1 * tg.u; color: "#999999"
    }
}
