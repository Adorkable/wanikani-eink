.pragma library

// Rules for how the frontend reacts to a new view from the backend. Kept out
// of Main.qml so node can test them (app/test/viewrules.test.mjs).

// clearsInput: should the typed answer be wiped? Only when the question
// changes, or when this view is the reply to the answer just sent (waiting)
// and carries a notice (retry). Background re-renders of the same question
// (submit queue changed, toast) keep what the user is typing.
function clearsInput(prev, next, waiting) {
    if (next.screen !== "question") return false
    if (prev.screen !== "question" || next.ask !== prev.ask) return true
    if (JSON.stringify(next.item) !== JSON.stringify(prev.item)) return true
    return !!(waiting && next.notice)
}

// bandStyle: the question band's look. Three distinct grays so the question
// type shows at a glance on e-ink: meaning = white with an outline,
// kanji reading = light gray, vocabulary reading = black.
function bandStyle(type, ask) {
    if (ask !== "reading") return { fill: "white", text: "black", outline: true }
    if (type === "Kanji") return { fill: "#b4b4b4", text: "black", outline: false }
    return { fill: "black", text: "white", outline: false }
}

// opensSheet: is this a new wrong-answer sheet (not a re-render of one)?
function opensSheet(prev, next) {
    return next.screen === "wrong" && prev.screen !== "wrong"
}
