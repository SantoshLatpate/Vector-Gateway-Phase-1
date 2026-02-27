# Search by text & multi-tenant

## Why you don’t give a “point” (vector) to search

- **Before:** The API only accepted a **vector** (768 numbers). Someone had to produce that vector (e.g. via an embedding model) and paste it. That’s not user-friendly.
- **Now:** You can send a **text query** (e.g. `"machine learning transformers"`). The backend turns that into a vector using an **embedding service**, then runs vector search. So users get **fast, natural search** without dealing with vectors.

## How it works

1. User (or your app) sends a **text query** to `POST /api/search` with `{"query": "your search text", "limit": 10}`.
2. Backend calls the **embedding service** (e.g. InstructorXL) to get a 768-dim vector for that text. **Same query is cached** so repeated searches are fast.
3. Backend runs **vector search** in Qdrant with that vector and returns the nearest results (e.g. Arxiv titles).
4. Optional **tenant_id** in the body filters results by tenant (multi-tenant).

## Multi-tenant

- Include **tenant_id** in the payload when you **upsert** points (e.g. from your app or ETL). Example payload: `{"tenant_id": "acme", "title": "...", "DOI": "..."}`.
- When **searching**, send `"tenant_id": "acme"` so only that tenant’s data is searched. Omit it for “global” search across all data.

## Fast response

- **Embedding cache:** Repeated identical queries reuse the same vector (in-memory), so no extra embedding call.
- **Qdrant:** Vector search is indexed and low-latency.
- **Limit:** Default limit is 10; you can send up to 50 per request.

## Running the embedding service

With Docker Compose, the embedding service starts automatically and the backend uses it:

```bash
docker compose up --build
```

Backend env: `EMBEDDING_SERVICE_URL=http://embedding:5000/embed`.

To run the embedding service **locally** (e.g. for dev):

```bash
cd deploy/embedding-service
pip install -r requirements.txt
python app.py
```

Then set in the backend (or `.env`): `EMBEDDING_SERVICE_URL=http://localhost:5000/embed`.

The service expects:

- **Request:** `POST /embed` with `{"text": "your query"}`.
- **Response:** `{"vector": [0.1, -0.2, ...]}` (768 floats for Arxiv).

## API summary

| Request body | Behavior |
|-------------|----------|
| `{"query": "machine learning", "limit": 10}` | Text search (needs embedding service). Fast, cached. |
| `{"query": "ml", "tenant_id": "acme", "limit": 5}` | Same, restricted to tenant `acme`. |
| `{"vector": [0.1, ...], "limit": 10}` | Direct vector search (no embedding). |
