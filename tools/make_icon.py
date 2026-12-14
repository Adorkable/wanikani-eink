"""Draw app/icon.png: a black ワ in a rounded black frame. Run once with the venv python."""
import os
import sys
from pathlib import Path

os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")
from PySide6.QtCore import QRectF, Qt
from PySide6.QtGui import QFont, QFontDatabase, QGuiApplication, QImage, QPainter, QPen

ROOT = Path(__file__).resolve().parents[1]
app = QGuiApplication(sys.argv)
fid = QFontDatabase.addApplicationFont(str(ROOT / "app" / "fonts" / "NotoSansJP-Regular.otf"))
family = QFontDatabase.applicationFontFamilies(fid)[0]

size = 256
img = QImage(size, size, QImage.Format.Format_ARGB32)
img.fill(Qt.GlobalColor.white)
p = QPainter(img)
p.setRenderHint(QPainter.RenderHint.Antialiasing)
p.setPen(QPen(Qt.GlobalColor.black, 12))
p.drawRoundedRect(QRectF(10, 10, size - 20, size - 20), 36, 36)
font = QFont(family)
font.setPixelSize(170)
p.setFont(font)
p.drawText(QRectF(0, -6, size, size), Qt.AlignmentFlag.AlignCenter, "ワ")
p.end()
img.save(str(ROOT / "app" / "icon.png"))
print("wrote app/icon.png")
