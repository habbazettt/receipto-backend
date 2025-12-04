from flask import Flask, request, jsonify # type: ignore
from PIL import Image # type: ignore
import pytesseract # type: ignore
import io

app = Flask(__name__)

@app.route("/", methods=["GET"])
def hello():
    return jsonify({"status":"ok","service":"ocr-tesseract"})

@app.route("/ocr", methods=["POST"])
def ocr():
    """
    Expects multipart/form-data with 'file' field (image)
    Returns:
    {
      "text": "...",
      "lines": [...],
    }
    """
    if 'file' not in request.files:
        return jsonify({"error":"file part is missing"}), 400

    f = request.files['file']
    try:
        img = Image.open(f.stream).convert("RGB")
    except Exception as e:
        return jsonify({"error":"invalid image","detail": str(e)}), 400

    # full text
    text = pytesseract.image_to_string(img)

    # simple line-splitting
    lines = [line.strip() for line in text.splitlines() if line.strip()]

    return jsonify({
        "text": text,
        "lines": lines,
    })