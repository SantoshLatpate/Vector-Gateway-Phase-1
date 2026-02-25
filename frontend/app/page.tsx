"use client";

import { useState } from "react";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

type Health = { status: string; timestamp: string; service: string };
type SearchResult = { id: string; score: number; payload?: Record<string, unknown> };
type SearchResponse = { results: SearchResult[] };

export default function Home() {
  const [health, setHealth] = useState<Health | null>(null);
  const [searchVector, setSearchVector] = useState("");
  const [searchResults, setSearchResults] = useState<SearchResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function checkHealth() {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/health`);
      const data = await res.json();
      setHealth(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to fetch health");
    } finally {
      setLoading(false);
    }
  }

  async function doSearch() {
    setLoading(true);
    setError(null);
    setSearchResults(null);
    try {
      const vector = searchVector.trim().split(/[\s,]+/).map(Number);
      if (vector.some(isNaN)) {
        setError("Enter numbers only, e.g. 0.2 0.1 0.9 0.7");
        return;
      }
      const res = await fetch(`${API_BASE}/api/search`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ vector, limit: 5 }),
      });
      const data = await res.json();
      setSearchResults(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Search failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen p-8 bg-slate-900 text-slate-100">
      <h1 className="text-2xl font-bold mb-6">Vector Gateway</h1>

      <section className="mb-8">
        <h2 className="text-lg font-semibold mb-2">Health</h2>
        <button
          onClick={checkHealth}
          disabled={loading}
          className="px-4 py-2 bg-emerald-600 rounded hover:bg-emerald-500 disabled:opacity-50"
        >
          Check health
        </button>
        {health && (
          <pre className="mt-2 p-3 bg-slate-800 rounded text-sm overflow-auto">
            {JSON.stringify(health, null, 2)}
          </pre>
        )}
      </section>

      <section>
        <h2 className="text-lg font-semibold mb-2">Vector search</h2>
        <p className="text-slate-400 text-sm mb-2">
          Enter vector as numbers (e.g. 0.2 0.1 0.9 0.7 for 4 dimensions)
        </p>
        <input
          type="text"
          value={searchVector}
          onChange={(e) => setSearchVector(e.target.value)}
          placeholder="0.2 0.1 0.9 0.7"
          className="w-full max-w-md px-3 py-2 rounded bg-slate-800 border border-slate-600 mb-2"
        />
        <button
          onClick={doSearch}
          disabled={loading}
          className="px-4 py-2 bg-blue-600 rounded hover:bg-blue-500 disabled:opacity-50 block"
        >
          Search
        </button>
        {searchResults && (
          <pre className="mt-2 p-3 bg-slate-800 rounded text-sm overflow-auto">
            {JSON.stringify(searchResults, null, 2)}
          </pre>
        )}
      </section>

      {error && (
        <p className="mt-4 text-red-400" role="alert">
          {error}
        </p>
      )}
    </main>
  );
}
