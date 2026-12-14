import QtQuick

// A plain e-ink button: black outline, or solid black when primary.
// Pressed state inverts instantly; there are no animations.
Rectangle {
    id: btn
    property string text: ""
    property bool primary: false
    property real u: 1
    property string fontFamily: ""
    property real fontSize: 44 * u
    signal clicked()

    implicitWidth: label.implicitWidth + 96 * u
    implicitHeight: 110 * u
    radius: 10 * u
    border.width: 3 * u
    border.color: "black"
    color: (primary !== area.pressed) ? "black" : "white"

    Text {
        id: label
        anchors.centerIn: parent
        text: btn.text
        font.family: btn.fontFamily
        font.pixelSize: btn.fontSize
        color: (btn.primary !== area.pressed) ? "white" : "black"
    }
    MouseArea {
        id: area
        anchors.fill: parent
        onClicked: btn.clicked()
    }
}
