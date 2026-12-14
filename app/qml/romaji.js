.pragma library

// Romaji -> hiragana, for typing readings. The typed romaji is kept as-is and
// converted in full on every keystroke, so "konnichiha" becomes こんにちは.

var BASE = {
    a: "あ", i: "い", u: "う", e: "え", o: "お",
    ka: "か", ki: "き", ku: "く", ke: "け", ko: "こ",
    ga: "が", gi: "ぎ", gu: "ぐ", ge: "げ", go: "ご",
    sa: "さ", si: "し", shi: "し", su: "す", se: "せ", so: "そ",
    za: "ざ", zi: "じ", ji: "じ", zu: "ず", ze: "ぜ", zo: "ぞ",
    ta: "た", ti: "ち", chi: "ち", tu: "つ", tsu: "つ", te: "て", to: "と",
    da: "だ", di: "ぢ", du: "づ", de: "で", do: "ど",
    na: "な", ni: "に", nu: "ぬ", ne: "ね", no: "の",
    ha: "は", hi: "ひ", hu: "ふ", fu: "ふ", he: "へ", ho: "ほ",
    ba: "ば", bi: "び", bu: "ぶ", be: "べ", bo: "ぼ",
    pa: "ぱ", pi: "ぴ", pu: "ぷ", pe: "ぺ", po: "ぽ",
    ma: "ま", mi: "み", mu: "む", me: "め", mo: "も",
    ya: "や", yu: "ゆ", yo: "よ",
    ra: "ら", ri: "り", ru: "る", re: "れ", ro: "ろ",
    la: "ら", li: "り", lu: "る", le: "れ", lo: "ろ",
    wa: "わ", wi: "うぃ", we: "うぇ", wo: "を",
    va: "ゔぁ", vi: "ゔぃ", vu: "ゔ", ve: "ゔぇ", vo: "ゔぉ",
    fa: "ふぁ", fi: "ふぃ", fe: "ふぇ", fo: "ふぉ",
    ja: "じゃ", ju: "じゅ", je: "じぇ", jo: "じょ",
    sha: "しゃ", shu: "しゅ", she: "しぇ", sho: "しょ",
    cha: "ちゃ", chu: "ちゅ", che: "ちぇ", cho: "ちょ",
    tsa: "つぁ", tsi: "つぃ", tse: "つぇ", tso: "つぉ",
    thi: "てぃ", dhi: "でぃ", twu: "とぅ", dwu: "どぅ",
    // small kana
    xa: "ぁ", xi: "ぃ", xu: "ぅ", xe: "ぇ", xo: "ぉ",
    xya: "ゃ", xyu: "ゅ", xyo: "ょ", lya: "ゃ", lyu: "ゅ", lyo: "ょ",
    xtu: "っ", xtsu: "っ", ltu: "っ", ltsu: "っ", xwa: "ゎ", lwa: "ゎ",
    xka: "ゕ", xke: "ゖ"
};

// yōon: consonant + y + vowel, e.g. kya -> きゃ
var YOON = { k: "き", g: "ぎ", s: "し", z: "じ", t: "ち", c: "ち", d: "ぢ", n: "に",
             h: "ひ", b: "び", p: "ぴ", m: "み", r: "り", l: "り", j: "じ" };
var SMALL_Y = { a: "ゃ", u: "ゅ", o: "ょ", i: "ぃ", e: "ぇ" };

var TABLE = (function () {
    var t = {};
    for (var k in BASE) t[k] = BASE[k];
    for (var c in YOON)
        for (var v in SMALL_Y) {
            var key = c + "y" + v;
            if (!(key in t)) t[key] = YOON[c] + SMALL_Y[v];
        }
    t["-"] = "ー";
    return t;
})();

function isVowel(c) { return "aiueo".indexOf(c) >= 0; }
function isLetter(c) { return c >= "a" && c <= "z"; }

// toKana converts romaji to hiragana. Unfinished syllables stay in latin
// letters; a trailing "n" becomes ん only when finalize is true.
function toKana(input, finalize) {
    var s = String(input).toLowerCase();
    var out = "";
    var i = 0;
    while (i < s.length) {
        var c = s[i];
        var next = s[i + 1];
        if (c === "n") {
            if (next === "'") { out += "ん"; i += 2; continue; }
            if (next === "n") {
                // "nn" + vowel/y: ん, and the second n starts the next syllable.
                var third = s[i + 2];
                if (third !== undefined && (isVowel(third) || third === "y")) { out += "ん"; i += 1; }
                else { out += "ん"; i += 2; }
                continue;
            }
            if (next === undefined) { out += finalize ? "ん" : "n"; i += 1; continue; }
            if (isLetter(next) && !isVowel(next) && next !== "y") { out += "ん"; i += 1; continue; }
        }
        // Doubled consonant: っ
        if (isLetter(c) && !isVowel(c) && c === next) { out += "っ"; i += 1; continue; }
        // "tch" as in "matcha"
        if (c === "t" && next === "c" && s[i + 2] === "h") { out += "っ"; i += 1; continue; }
        var matched = false;
        for (var len = 4; len >= 1; len--) {
            var sub = s.substr(i, len);
            if (sub.length === len && TABLE[sub] !== undefined) {
                out += TABLE[sub];
                i += len;
                matched = true;
                break;
            }
        }
        if (!matched) { out += c; i += 1; }
    }
    return out;
}

// Single kana -> a romaji spelling that converts back to it.
var REVERSE = (function () {
    var r = { "ん": "n'", "ー": "-" };
    for (var k in TABLE) {
        var v = TABLE[k];
        if (v.length === 1 && (!(v in r) || k.length < r[v].length)) r[v] = k;
    }
    return r;
})();

// backspace deletes the last displayed character (a whole kana when
// converting) and returns the new raw romaji.
function backspace(raw, convert) {
    if (!convert) return raw.slice(0, -1);
    var target = toKana(raw, false).slice(0, -1);
    var best = 0;
    for (var p = raw.length; p >= 0; p--) {
        var d = toKana(raw.slice(0, p), false);
        if (d === target) return raw.slice(0, p);
        if (best === 0 && target.indexOf(d) === 0) best = p;
    }
    // Keep the longest prefix that still matches, then spell the rest.
    var shown = toKana(raw.slice(0, best), false);
    var rest = target.slice(shown.length);
    var out = raw.slice(0, best);
    for (var i = 0; i < rest.length; i++)
        out += REVERSE[rest[i]] !== undefined ? REVERSE[rest[i]] : rest[i];
    return out;
}
