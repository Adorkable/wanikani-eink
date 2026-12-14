// Tests for app/qml/romaji.js. Run with: node --test app/test
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const src = readFileSync(new URL("../qml/romaji.js", import.meta.url), "utf8")
    .replace(/^\.pragma library\s*/, "");
const R = new Function(src + "\nreturn { toKana, backspace };")();

test("converts words", () => {
    const cases = {
        gakkou: "がっこう",
        konnichiha: "こんにちは",
        konnnichiha: "こんにちは",
        onna: "おんな",
        shinnyuu: "しんにゅう",
        kanji: "かんじ",
        "gen'an": "げんあん",
        kyou: "きょう",
        jouzu: "じょうず",
        tsukue: "つくえ",
        matcha: "まっちゃ",
        sanpo: "さんぽ",
        "ra-men": "らーめん",
        hito: "ひと",
        ichi: "いち",
        chuugoku: "ちゅうごく",
        shi: "し", si: "し", fu: "ふ", hu: "ふ", ji: "じ", zi: "じ",
    };
    for (const [romaji, kana] of Object.entries(cases)) {
        assert.equal(R.toKana(romaji, true), kana, romaji);
    }
});

test("live typing keeps unfinished syllables in latin", () => {
    assert.equal(R.toKana("k", false), "k");
    assert.equal(R.toKana("ky", false), "ky");
    assert.equal(R.toKana("kan", false), "かn");
    assert.equal(R.toKana("kan", true), "かん");
    assert.equal(R.toKana("gak", false), "がk");
    assert.equal(R.toKana("gakk", false), "がっk");
    assert.equal(R.toKana("konn", false), "こん");
});

test("backspace removes a whole kana", () => {
    assert.equal(R.backspace("gakkou", true), "gakko");   // がっこう -> がっこ
    const shown = (raw) => R.toKana(R.backspace(raw, true), false);
    assert.equal(shown("gakko"), "がっ");
    assert.equal(R.toKana(R.backspace("gakko", true) + "ko", false), "がっこ");
    assert.equal(shown("kyou"), "きょ");
    assert.equal(shown("kyo"), "き");
    assert.equal(shown("konnichiha"), "こんにち");
    assert.equal(shown("kon"), "こ");
    assert.equal(R.backspace("shi", true), "");          // し -> (empty)
    assert.equal(R.backspace("kan", true), "ka");         // かn -> か
    assert.equal(R.backspace("school", false), "schoo");
    assert.equal(R.backspace("", true), "");
});
