"""Локальный сервер распознавания. Модели загружаются один раз."""
import io
import json
import os
import sys
import traceback
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

import torch
from PIL import Image

root = Path(__file__).resolve().parent.parent / "card-generator"
sys.path.insert(0, os.getenv("CARD_PROJECT", str(root)))
from model_module.line_detection.unet import detect_lines, load_unet, ROOT
from model_module.ocr.ocr import load_ocr, read_lines, WEIGHTS
from model_module.predict import load_model

corners = load_model(ROOT / "best_model.pth")
lines = load_unet()
reader, classifier = load_ocr(WEIGHTS)


@torch.inference_mode()
def recognize(data):
    photo = io.BytesIO(data)
    with Image.open(photo) as image:
        if image.format not in ("JPEG", "PNG") or image.width * image.height > 25000000:
            raise ValueError()
    photo.seek(0)
    gray, boxes = detect_lines(photo, model=lines, corner_model=corners)
    result = {}
    if boxes:
        texts = read_lines(reader, gray, boxes[:40])
        for field, text in zip(classifier.predict(texts), texts):
            if text.strip() and field in ("name", "phone", "email", "company", "position"):
                result.setdefault(field, text.strip())
    return result


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != "/recognize":
            return self.send_error(404)
        size = int(self.headers.get("Content-Length", 0))
        if not 0 < size <= 10 * 1024 * 1024:
            return self.send_error(413)
        try:
            contact = recognize(self.rfile.read(size))
        except (ValueError, OSError, Image.DecompressionBombError):
            return self.send_error(422)
        except Exception:
            traceback.print_exc()
            return self.send_error(500)
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(contact).encode())


if __name__ == "__main__":
    HTTPServer(("127.0.0.1", 8090), Handler).serve_forever()

