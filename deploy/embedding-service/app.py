"""
Minimal embedding service for Arxiv-style search.
POST /embed with {"text": "your search query"} -> {"vector": [768 floats]}.
Uses InstructorXL with the Arxiv title instruction so vectors match the dataset.
"""
import os
from flask import Flask, request, jsonify

app = Flask(__name__)

# Lazy-load model on first request
_model = None
_INSTRUCTION = "Represent the Research Paper title for retrieval; Input:"

def get_model():
    global _model
    if _model is None:
        from InstructorEmbedding import INSTRUCTOR
        _model = INSTRUCTOR("hkunlp/instructor-xl")
    return _model

@app.route("/embed", methods=["POST"])
def embed():
    try:
        data = request.get_json() or {}
        text = (data.get("text") or "").strip()
        if not text:
            return jsonify({"error": "missing or empty 'text'"}), 400
        model = get_model()
        # instruction + input format for title retrieval
        embeddings = model.encode([[ _INSTRUCTION, text ]])
        vector = embeddings[0].tolist()
        return jsonify({"vector": vector})
    except Exception as e:
        return jsonify({"error": str(e)}), 500

@app.route("/health", methods=["GET"])
def health():
    return jsonify({"status": "ok"})

if __name__ == "__main__":
    port = int(os.environ.get("PORT", 5000))
    app.run(host="0.0.0.0", port=port)
