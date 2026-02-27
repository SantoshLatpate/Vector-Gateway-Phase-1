# Load Arxiv.org Titles into Docker Qdrant

The Arxiv titles dataset has **768-dimensional** vectors (InstructorXL). You can restore it **from URL** (no need to keep the downloaded file) or **from a local snapshot file**.

## Prerequisites

- Qdrant running in Docker (e.g. `docker compose up -d qdrant` or your existing stack).
- For URL restore: Qdrant will download ~7.1 GB from the snapshot URL.
- For file upload: snapshot file on your machine.

---

## Option 1: Restore from URL (recommended)

Qdrant will download and restore the snapshot. No need to host the file yourself.

1. **Start Qdrant** (if not already running):

   ```bash
   cd /path/to/Vector-GateWay
   docker compose up -d qdrant
   ```

2. **Trigger restore** (replace `localhost` with your Qdrant host if different):

   ```bash
   curl -X PUT "http://localhost:6333/collections/arxiv_titles/snapshots/recover" \
     -H "Content-Type: application/json" \
     -d '{"location": "https://snapshots.qdrant.io/arxiv_titles-3083016565637815127-2023-05-29-13-56-22.snapshot"}'
   ```

3. **Wait**. The snapshot is ~7.1 GB; restore can take several minutes. Check collection status:

   ```bash
   curl "http://localhost:6333/collections/arxiv_titles"
   ```

   When ready, you’ll see vector count and index status.

---

## Option 2: Restore from a local snapshot file

If you already downloaded the `.snapshot` file:

1. **Start Qdrant** with a volume so data persists (you already have this in `docker-compose.yml`).

2. **Upload the snapshot** (run from the directory that contains your `.snapshot` file, or use the full path):

   ```bash
   curl -X POST "http://localhost:6333/collections/arxiv_titles/snapshots/upload?wait=true" \
     -F "snapshot=@/path/to/arxiv_titles-3083016565637815127-2023-05-29-13-56-22.snapshot"
   ```

   Replace `/path/to/...` with the actual path to your downloaded file.

3. **Check the collection**:

   ```bash
   curl "http://localhost:6333/collections/arxiv_titles"
   ```

---

## After restore

- **Collection name:** `arxiv_titles`
- **Vector size:** 768 (not 4). Your current app backend uses 4D vectors for the `vectors` collection.
- **Payload fields:** `title`, `DOI`.

To **search** this collection you need **768-dim query vectors** (e.g. from InstructorXL with the same instruction: *"Represent the Research Paper title for retrieval; Input:"*). You can:

- Use Qdrant REST API directly: `POST http://localhost:6333/collections/arxiv_titles/points/search` with a 768-dim vector, or
- Add a separate endpoint in your Go backend that uses an embedding model to turn text into 768D and queries `arxiv_titles`.

---

## Quick test (after restore)

List a few points (no vector needed):

```bash
curl -X POST "http://localhost:6333/collections/arxiv_titles/points/scroll" \
  -H "Content-Type: application/json" \
  -d '{"limit": 3, "with_payload": true}'
```

You should see points with `title` and `DOI` in the payload.
