// Tests for app/qml/viewrules.js. Run with: node --test app/test
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const src = readFileSync(new URL("../qml/viewrules.js", import.meta.url), "utf8")
    .replace(/^\.pragma library\s*/, "");
const V = new Function(src + "\nreturn { clearsInput, opensSheet, bandStyle };")();

test("meaning, kanji reading and vocabulary reading bands all differ", () => {
    const meaning = V.bandStyle("Kanji", "meaning");
    const kanji = V.bandStyle("Kanji", "reading");
    const vocab = V.bandStyle("Vocabulary", "reading");
    assert.deepEqual(meaning, { fill: "white", text: "black", outline: true });
    assert.deepEqual(kanji, { fill: "#b4b4b4", text: "black", outline: false });
    assert.deepEqual(vocab, { fill: "black", text: "white", outline: false });
    // every meaning question looks the same, whatever the item type
    assert.deepEqual(V.bandStyle("Radical", "meaning"), meaning);
    assert.deepEqual(V.bandStyle("Vocabulary", "meaning"), meaning);
    assert.deepEqual(V.bandStyle("Kana Vocabulary", "reading"), vocab);
});

const school = { type: "Vocabulary", characters: "学校", image: "" };
const q = (extra) => ({ screen: "question", ask: "meaning", item: school, ...extra });

test("a re-render of the same question keeps what was typed", () => {
    // e.g. the submit queue changed while the "Close enough" notice is up
    const prev = q({ notice: "Close enough: School" });
    assert.equal(V.clearsInput(prev, q({ notice: "Close enough: School", pending: 1 }), false), false);
    assert.equal(V.clearsInput(q(), q({ pending: 2 }), false), false);
});

test("a new question or the reply to an answer clears the input", () => {
    assert.equal(V.clearsInput(q(), q({ ask: "reading" }), false), true);
    assert.equal(V.clearsInput(q(), q({ item: { ...school, characters: "一" } }), false), true);
    assert.equal(V.clearsInput({ screen: "wrong" }, q({ notice: "Undone. Try again." }), false), true);
    // retry ("we want the on'yomi") is the reply to the answer just sent
    assert.equal(V.clearsInput(q({ ask: "reading" }), q({ ask: "reading", notice: "Right reading, but…" }), true), true);
});

test("the sheet resets its tab only when a new wrong view arrives", () => {
    assert.equal(V.opensSheet(q(), { screen: "wrong" }), true);
    assert.equal(V.opensSheet({ screen: "wrong" }, { screen: "wrong", toast: "x" }), false);
});
