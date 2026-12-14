"""Render each app screen to a PNG on a PC, using a mock AppLoad module.

Usage: .venv/Scripts/python tools/remarkable-preview/preview.py [out_dir]
"""
import json
import os
import sys
from pathlib import Path

os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")

from PySide6.QtCore import Q_ARG, QMetaObject, QObject, QUrl
from PySide6.QtGui import QGuiApplication
from PySide6.QtQuick import QQuickView, QQuickWindow, QSGRendererInterface

ROOT = Path(__file__).resolve().parents[2]
MAIN = ROOT / "app" / "qml" / "Main.qml"

school = {"type": "Vocabulary", "characters": "学校", "image": ""}
DEFAULTS = {"lightning": False, "confirmCorrect": False, "autoShow": True, "exactMatch": False,
            "allowUndo": True, "allowSkip": False, "tabKanji": True, "tabSentences": True, "tabStats": True}
DETAILS = {
    "reading": {"readings": ["がっこう"],
                "mnemonic": "When <b>学</b> (がく) meets <b>校</b> (こう), the く shrinks into a small っ: "
                            "<u>がっこう</u>. Picture the school bell cutting you off mid-word.",
                "hint": "Say it fast: がく + こう.", "note": "not がこう: double っ!"},
    "meaning": {"meanings": ["School"], "synonyms": ["academy"], "partsOfSpeech": ["noun"],
                "mnemonic": "The place where you <b>study</b> is a <b>school</b>.", "hint": "", "note": ""},
    "components": [{"characters": "学", "meaning": "Study", "reading": "がく"},
                   {"characters": "校", "meaning": "School", "reading": "こう"}],
    "componentsLabel": "Kanji",
    "sentences": [{"ja": "学校に行きます。", "en": "I go to school."},
                  {"ja": "この学校は大きいですね。", "en": "This school is big, isn't it?"}],
    "stats": {"stage": "Guru II", "meaningPct": 92, "readingPct": 85, "meaningStreak": 6, "readingStreak": 2},
    "canEdit": True,
}
WRONG = {"screen": "wrong", "done": 6, "remaining": 36, "item": school, "ask": "reading",
         "wrong": {"given": "がこう", "meanings": ["School"], "readings": ["がっこう"]},
         "details": DETAILS, "settings": DEFAULTS}
LONG = ("When <b>学</b> meets <b>校</b>, the く shrinks into a small っ. " * 14).strip()
# About the length of a typical WaniKani meaning mnemonic and hint.
REAL_MNEMONIC = (
    "A <b>school</b> is where you go to <b>study</b>, so put the two together: the 学 study kanji and "
    "the 校 school kanji make the place you go to study, a <b>school</b>. Imagine walking up to the gates "
    "on your first day. Everyone's carrying a huge stack of books, the bell is ringing, and you're late "
    "because you didn't know which building was yours. It's a big school, isn't it? Remember that feeling "
    "of being lost among all the buildings, and you'll remember that this word means school.")
REAL_HINT = ("Don't mix this up with 学生 (student). That's the person who studies; this is the place "
             "they go to do it.")
QUESTION_READING = {"screen": "question", "done": 6, "remaining": 36, "item": school, "ask": "reading",
                    "settings": DEFAULTS}
SCENES = {
    "home": {"view": {"screen": "home", "available": 42, "pending": 0}},
    "question-meaning": {"view": {"screen": "question", "done": 5, "remaining": 37,
                                  "item": {"type": "Kanji", "characters": "一", "image": ""},
                                  "ask": "meaning",
                                  "last": {"characters": "人", "answer": "じん"}},
                         "raw": "on"},
    "question-reading": {"view": {"screen": "question", "done": 6, "remaining": 36, "pending": 2,
                                  "item": school, "ask": "reading"},
                         "raw": "gakkou"},
    "question-retry": {"view": {"screen": "question", "done": 6, "remaining": 36,
                                "item": {"type": "Kanji", "characters": "一", "image": ""},
                                "ask": "reading",
                                "notice": "Right reading, but we want the on'yomi."}},
    "question-long": {"view": {"screen": "question", "done": 1, "remaining": 3,
                               "item": {"type": "Vocabulary", "characters": "一人ぼっちで食べる", "image": ""},
                               "ask": "meaning"}},
    "question-radical-noimage": {"view": {"screen": "question", "done": 1, "remaining": 3,
                                          "item": {"type": "Radical", "characters": "", "image": ""},
                                          "ask": "meaning"}},
    "wrong": {"view": {"screen": "wrong", "done": 6, "remaining": 36, "item": school, "ask": "reading",
                       "wrong": {"given": "がこう", "meanings": ["School"], "readings": ["がっこう"]}}},
    "done": {"view": {"screen": "done", "summary": {"reviewed": 42, "correctPct": 88, "missed": [
        {"characters": "学校", "meaning": "School", "reading": "がっこう"},
        {"characters": "一", "meaning": "One", "reading": "いち"},
        {"characters": "", "image": "", "meaning": "Gun"}]}}},
    "setup": {"view": {"screen": "setup", "message": "/home/root/.config/wanikani-rm/token"}},
    # ---- v2 ----
    "correct-confirm": {"view": {"screen": "correct", "done": 7, "remaining": 35, "item": school,
                                 "ask": "reading", "given": "がっこう"}},
    "wrong-hidden": {"view": {**WRONG, "settings": {**DEFAULTS, "autoShow": False}}},
    "sheet-reading": {"view": WRONG},
    "sheet-meaning": {"view": WRONG, "props": {"sheet.tab": "meaning"}},
    "sheet-kanji": {"view": WRONG, "props": {"sheet.tab": "components"}},
    "sheet-sentences": {"view": WRONG, "props": {"sheet.tab": "sentences"}},
    "sheet-stats": {"view": WRONG, "props": {"sheet.tab": "stats"}},
    "sheet-long-mnemonic": {"view": {**WRONG, "details": {**DETAILS, "reading": {
        **DETAILS["reading"], "mnemonic": LONG}}}},
    "sheet-meaning-real": {"view": {**WRONG, "ask": "meaning", "details": {**DETAILS, "meaning": {
        **DETAILS["meaning"], "mnemonic": REAL_MNEMONIC, "hint": REAL_HINT,
        "note": "think: gates + bell"}}}},
    "sheet-meaning-more": {"view": {**WRONG, "ask": "meaning", "details": {**DETAILS, "meaning": {
        **DETAILS["meaning"], "mnemonic": REAL_MNEMONIC + " " + REAL_MNEMONIC, "hint": REAL_HINT}}},
        "props": {"sheet.more": True}},
    # Transitions: question → wrong on a reading miss must open on Reading.
    "seq-reading-miss": {"view": QUESTION_READING, "then": [WRONG]},
    # A background re-render of the same question keeps what was typed.
    "seq-rerender-keeps-input": {"view": {**QUESTION_READING, "notice": "Close enough: がっこう"},
                                 "raw": "gak",
                                 "then": [{**QUESTION_READING, "notice": "Close enough: がっこう", "pending": 1}]},
    "settings": {"view": {"screen": "home", "available": 42, "settings": DEFAULTS, "version": "0.5.0"},
                 "props": {"overlay": "settings"}},
    "editor-note": {"view": WRONG, "props": {"overlay": "editor", "editField": "reading_note",
                                             "editor.text": "Remember: the く turns into っ"}},
    "editor-synonyms": {"view": WRONG, "props": {"overlay": "editor", "editField": "synonyms",
                                                 "editor.text": "acad"}},
    "token": {"view": {"screen": "home", "available": 42, "tokenHint": "…3f9a",
                       "tokenPage": {"urls": ["http://10.11.99.1:8735", "http://192.168.1.42:8735"],
                                     "port": 8735, "code": "4821", "used": False}},
              "props": {"overlay": "token", "tokenEntry.text": "1d2c3b4a-0000-4abc"}},
    "token-rejected": {"view": {"screen": "home", "available": 42, "tokenHint": "…3f9a",
                                "tokenStatus": "rejected"},
                       "props": {"overlay": "token", "tokenEntry.sent": True}},
    # A status left over from an earlier save must not close or mark the screen.
    # A pasted token being checked shows its status on the tablet too.
    "token-paste-checking": {"view": {"screen": "error", "message": "x", "tokenStatus": "checking",
                                      "tokenPage": {"urls": ["http://10.11.99.1:8735"], "port": 8735,
                                                    "code": "4821", "used": True}},
                             "props": {"overlay": "token"}},
    "token-reopened":{"view": {"screen": "home", "available": 42, "tokenHint": "…3f9a",
                                "tokenStatus": "saved"}, "props": {"overlay": "token"}},
    "keyboard-symbols": {"view": WRONG, "props": {"overlay": "editor", "editField": "meaning_note",
                                                  "editorKeyboard.keyset": "sym"}},
    "wrapping-up": {"view": {"screen": "question", "done": 30, "remaining": 3, "wrappingUp": True,
                             "item": school, "ask": "meaning", "settings": {**DEFAULTS, "allowSkip": True}}},
    "toast": {"view": {**WRONG, "toast": "WaniKani refused the edit: the token needs study_materials:create and "
                                         "study_materials:update. Change it in Settings → API token."}},
    "error-auth": {"view": {"screen": "error",
                            "message": "WaniKani rejected the API token. Tap Change token below to enter a new one."}},
    "error": {"view": {"screen": "error", "message": "Can't reach WaniKani. Is wifi on?"}},
    "loading": {"view": {"screen": "loading", "message": "Loading 42 reviews…"}},
}


def main():
    out = Path(sys.argv[1] if len(sys.argv) > 1 else ROOT / "build" / "remarkable-preview")
    out.mkdir(parents=True, exist_ok=True)
    QQuickWindow.setGraphicsApi(QSGRendererInterface.GraphicsApi.Software)
    app = QGuiApplication(sys.argv)
    failures = 0
    for name, scene in SCENES.items():
        view = QQuickView()
        view.engine().addImportPath(str(Path(__file__).parent))
        view.rootContext().setContextProperty("mockView", json.dumps(scene["view"], ensure_ascii=False))
        view.setResizeMode(QQuickView.ResizeMode.SizeRootObjectToView)
        view.resize(1404, 1872)
        view.setSource(QUrl.fromLocalFile(str(MAIN)))
        if view.status() != QQuickView.Status.Ready:
            for e in view.errors():
                print(f"{name}: {e.toString()}")
            failures += 1
            continue
        view.show()
        for _ in range(20):
            app.processEvents()
        root = view.rootObject()
        props = dict(scene.get("props", {}))
        if "raw" in scene:
            props["raw"] = scene["raw"]
        for key, value in props.items():
            target, prop = root, key
            if "." in key:
                obj, prop = key.split(".", 1)
                target = root.findChild(QObject, obj)
                if target is None:
                    print(f"{name}: no object named {obj}")
                    failures += 1
                    continue
            target.setProperty(prop, value)
        for _ in range(10):
            app.processEvents()
        # Later views, delivered like backend messages (tests transitions).
        for later in scene.get("then", []):
            backend = root.findChild(QObject, "backend")
            QMetaObject.invokeMethod(backend, "deliver",
                                     Q_ARG("QVariant", json.dumps(later, ensure_ascii=False)))
            for _ in range(10):
                app.processEvents()
        img = view.grabWindow()
        img.save(str(out / f"{name}.png"))
        print(f"wrote {out / (name + '.png')}")
        view.close()
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
