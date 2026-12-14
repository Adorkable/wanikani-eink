"""Load the built resources.rcc the way AppLoad does and render the entry QML.

Usage: .venv/Scripts/python tools/remarkable-preview/check_bundle.py
"""
import json
import os
import sys
from pathlib import Path

os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")
from PySide6.QtCore import QResource, QUrl
from PySide6.QtGui import QGuiApplication
from PySide6.QtQuick import QQuickView, QQuickWindow, QSGRendererInterface

ROOT = Path(__file__).resolve().parents[2]
bundle = ROOT / "build" / "remarkable" / "wanikani"
manifest = json.loads((bundle / "manifest.json").read_text())

QQuickWindow.setGraphicsApi(QSGRendererInterface.GraphicsApi.Software)
app = QGuiApplication(sys.argv)
assert QResource.registerResource(str(bundle / "resources.rcc")), "rcc failed to register"

view = QQuickView()
view.engine().addImportPath(str(Path(__file__).parent))
view.rootContext().setContextProperty("mockView", json.dumps({
    "screen": "question", "done": 0, "remaining": 1, "ask": "reading",
    "item": {"type": "Vocabulary", "characters": "日本語", "image": ""}}, ensure_ascii=False))
view.setResizeMode(QQuickView.ResizeMode.SizeRootObjectToView)
view.resize(1404, 1872)
view.setSource(QUrl("qrc:" + manifest["entry"]))
if view.status() != QQuickView.Status.Ready:
    for e in view.errors():
        print(e.toString())
    sys.exit(1)
view.show()
for _ in range(20):
    app.processEvents()
view.rootObject().setProperty("raw", "nihongo")
for _ in range(5):
    app.processEvents()
out = ROOT / "build" / "remarkable-preview" / "bundle-check.png"
out.parent.mkdir(parents=True, exist_ok=True)
view.grabWindow().save(str(out))
print("font loaded:", view.rootObject().property("ff") or "(none)")
print("wrote", out)
