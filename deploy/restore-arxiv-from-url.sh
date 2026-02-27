#!/usr/bin/env bash
# Restore Arxiv.org titles snapshot into Docker Qdrant from URL.
# Usage: ./restore-arxiv-from-url.sh [Qdrant host]
# Example: ./restore-arxiv-from-url.sh
# Example: ./restore-arxiv-from-url.sh localhost:6333

set -e
HOST="${1:-localhost:6333}"
COLLECTION="arxiv_titles"
URL="https://snapshots.qdrant.io/arxiv_titles-3083016565637815127-2023-05-29-13-56-22.snapshot"

echo "Restoring Arxiv titles into http://${HOST} (collection: ${COLLECTION})..."
echo "Snapshot is ~7.1 GB; this may take several minutes."
echo ""

curl -s -X PUT "http://${HOST}/collections/${COLLECTION}/snapshots/recover" \
  -H "Content-Type: application/json" \
  -d "{\"location\": \"${URL}\"}"

echo ""
echo "Recover request sent. Check status with:"
echo "  curl http://${HOST}/collections/${COLLECTION}"
