"use client";

import { useState, useEffect } from "react";

const API_BASE =
  typeof window !== "undefined"
    ? (process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080")
    : process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

type Health = {
  status: string;
  timestamp: string;
  service: string;
  vector_db?: string;
};
type SearchResult = { id: string; score: number; payload?: Record<string, unknown> };
type SearchResponse = { results: SearchResult[] };
type SampleVector = { label: string; vector: number[] };
type DataPoint = { id: string; payload?: Record<string, unknown> };
type DataResponse = { count: number; points: DataPoint[] };

export default function Home() {
  const [health, setHealth] = useState<Health | null>(null);
  const [searchVector, setSearchVector] = useState("");
  const [searchResults, setSearchResults] = useState<SearchResponse | null>(null);
  const [healthLoading, setHealthLoading] = useState(false);
  const [searchLoading, setSearchLoading] = useState(false);
  const [seedLoading, setSeedLoading] = useState(false);
  const [seedMessage, setSeedMessage] = useState<string | null>(null);
  const [dataPoints, setDataPoints] = useState<DataResponse | null>(null);
  const [dataLoading, setDataLoading] = useState(false);
  const [sampleVectors, setSampleVectors] = useState<SampleVector[]>([]);
  const [vectorSize, setVectorSize] = useState(768);
  const [collectionName, setCollectionName] = useState("arxiv_titles");
  const [searchByTextEnabled, setSearchByTextEnabled] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [tenantId, setTenantId] = useState("");
  const [error, setError] = useState<string | null>(null);

  async function checkHealth() {
    setHealthLoading(true);
    setError(null);
    setHealth(null);
    try {
      const res = await fetch(`${API_BASE}/health`, {
        method: "GET",
        headers: { Accept: "application/json" },
      });
      const text = await res.text();
      if (!res.ok) {
        setError(`Health check failed: ${res.status} ${res.statusText}. ${text || ""}`);
        setHealthLoading(false);
        return;
      }
      let data: Health;
      try {
        data = JSON.parse(text) as Health;
      } catch {
        setError("Backend did not return valid JSON.");
        setHealthLoading(false);
        return;
      }
      setHealth(data);
    } catch (e) {
      const msg =
        e instanceof Error ? e.message : "Request failed";
      setError(
        `Cannot reach backend at ${API_BASE}. Is it running? (${msg})`
      );
    } finally {
      setHealthLoading(false);
    }
  }

  async function loadDataInDb() {
    setDataLoading(true);
    setError(null);
    setDataPoints(null);
    try {
      const res = await fetch(`${API_BASE}/api/data`);
      const text = await res.text();
      if (!res.ok) {
        setError(`Failed to load data: ${res.status}. ${text || ""}`);
        return;
      }
      const data = JSON.parse(text) as DataResponse;
      setDataPoints(data);
    } catch (e) {
      setError(`Cannot load data. (${e instanceof Error ? e.message : "Request failed"})`);
    } finally {
      setDataLoading(false);
    }
  }

  async function loadSampleData() {
    setSeedLoading(true);
    setError(null);
    setSeedMessage(null);
    try {
      const res = await fetch(`${API_BASE}/api/seed`, { method: "POST" });
      const text = await res.text();
      if (!res.ok) {
        setError(`Seed failed: ${res.status}. ${text || ""}`);
        return;
      }
      const data = JSON.parse(text) as { message?: string; count?: number };
      setSeedMessage(data.message || `Loaded ${data.count ?? 20} sample points.`);
    } catch (e) {
      setError(`Cannot reach backend. (${e instanceof Error ? e.message : "Request failed"})`);
    } finally {
      setSeedLoading(false);
    }
  }

  async function fetchConfig() {
    try {
      const res = await fetch(`${API_BASE}/api/config`);
      const data = (await res.json()) as { vector_size?: number; collection?: string; search_by_text?: boolean };
      if (data.vector_size != null) setVectorSize(data.vector_size);
      if (data.collection != null) setCollectionName(data.collection);
      if (data.search_by_text != null) setSearchByTextEnabled(data.search_by_text);
    } catch {
      setVectorSize(768);
      setCollectionName("arxiv_titles");
    }
  }

  async function fetchSampleVectors() {
    try {
      const res = await fetch(`${API_BASE}/api/sample-vectors`);
      const data = (await res.json()) as { sample_vectors?: SampleVector[] };
      setSampleVectors(data.sample_vectors || []);
    } catch {
      setSampleVectors([]);
    }
  }

  function useSampleVector(vec: number[]) {
    setSearchVector(vec.join(" "));
  }

  async function doSearch() {
    setSearchLoading(true);
    setError(null);
    setSearchResults(null);
    try {
      const body: { query?: string; vector?: number[]; tenant_id?: string; limit: number } = { limit: 10 };
      if (tenantId.trim()) body.tenant_id = tenantId.trim();
      if (searchByTextEnabled) {
        if (!searchQuery.trim()) {
          setError("Enter a search phrase (e.g. machine learning transformers).");
          setSearchLoading(false);
          return;
        }
        body.query = searchQuery.trim();
      } else {
        const vector = searchVector.trim().split(/[\s,]+/).map(Number);
        if (vector.length !== vectorSize || vector.some(isNaN)) {
          setError(`Enter exactly ${vectorSize} numbers (comma or space separated).`);
          setSearchLoading(false);
          return;
        }
        body.vector = vector;
      }
      const res = await fetch(`${API_BASE}/api/search`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });
      const text = await res.text();
      if (!res.ok) {
        setError(`Search failed: ${res.status}. ${text || ""}`);
        setSearchLoading(false);
        return;
      }
      let data: SearchResponse;
      try {
        data = JSON.parse(text) as SearchResponse;
      } catch {
        setError("Backend did not return valid JSON.");
        setSearchLoading(false);
        return;
      }
      setSearchResults(data);
    } catch (e) {
      setError(
        `Cannot reach backend at ${API_BASE}. (${e instanceof Error ? e.message : "Request failed"})`
      );
    } finally {
      setSearchLoading(false);
    }
  }

  const anyLoading = healthLoading || searchLoading || seedLoading || dataLoading;

  useEffect(() => {
    fetchConfig();
    fetchSampleVectors();
  }, []);

  return (
    <main className="min-h-screen p-8 bg-slate-900 text-slate-100">
      <h1 className="text-2xl font-bold mb-2">Vector Gateway</h1>
      <p className="text-slate-400 text-sm mb-6">
        API: <code className="bg-slate-800 px-1 rounded">{API_BASE}</code>
        {vectorSize > 0 && (
          <> · Collection: <code className="bg-slate-800 px-1 rounded">{collectionName}</code> · {vectorSize}D vectors</>
        )}
      </p>

      {/* Health section */}
      <section className="mb-8">
        <h2 className="text-lg font-semibold mb-3">Health check</h2>
        <button
          onClick={checkHealth}
          disabled={anyLoading}
          className="px-4 py-2 bg-emerald-600 rounded hover:bg-emerald-500 disabled:opacity-50 font-medium"
        >
          {healthLoading ? "Checking…" : "Check health"}
        </button>

        {health && (
          <div className="mt-4 p-4 bg-slate-800 rounded-lg border border-slate-700 space-y-3">
            <div className="flex flex-wrap gap-2 items-center">
              <span
                className={`inline-block px-2 py-1 rounded text-sm font-medium ${
                  health.status === "ok" ? "bg-emerald-700 text-emerald-100" : "bg-amber-700 text-amber-100"
                }`}
              >
                Status: {health.status}
              </span>
              {health.vector_db && (
                <span
                  className={`inline-block px-2 py-1 rounded text-sm font-medium ${
                    health.vector_db === "connected"
                      ? "bg-blue-700 text-blue-100"
                      : "bg-slate-600 text-slate-300"
                  }`}
                >
                  Vector DB: {health.vector_db}
                </span>
              )}
              <span className="text-slate-400 text-sm">
                Service: {health.service}
              </span>
            </div>
            <p className="text-slate-400 text-sm">
              Timestamp: {health.timestamp}
            </p>
            <details className="mt-2">
              <summary className="cursor-pointer text-slate-400 text-sm hover:text-slate-300">
                Raw JSON
              </summary>
              <pre className="mt-2 p-3 bg-slate-900 rounded text-sm overflow-auto text-slate-300">
                {JSON.stringify(health, null, 2)}
              </pre>
            </details>
          </div>
        )}
      </section>

      {/* Sample data (4D only) */}
      {vectorSize === 4 && (
        <section className="mb-8">
          <h2 className="text-lg font-semibold mb-2">Sample data</h2>
          <p className="text-slate-400 text-sm mb-2">
            Load 20 sample product-like points (name, category, price) into the vector DB for testing.
          </p>
          <button
            onClick={loadSampleData}
            disabled={anyLoading}
            className="px-4 py-2 bg-amber-600 rounded hover:bg-amber-500 disabled:opacity-50 font-medium"
          >
            {seedLoading ? "Loading…" : "Load sample data"}
          </button>
          {seedMessage && (
            <p className="mt-2 text-emerald-400 text-sm">{seedMessage}</p>
          )}
        </section>
      )}

      {/* View data in DB (local or cloud) */}
      <section className="mb-8">
        <h2 className="text-lg font-semibold mb-2">Data in vector DB</h2>
        <p className="text-slate-400 text-sm mb-2">
          View what is currently stored in the collection (same data whether you use local Qdrant or Qdrant Cloud).
        </p>
        <button
          onClick={loadDataInDb}
          disabled={anyLoading}
          className="px-4 py-2 bg-slate-600 rounded hover:bg-slate-500 disabled:opacity-50 font-medium"
        >
          {dataLoading ? "Loading…" : "View / refresh data"}
        </button>
        {dataPoints && (
          <div className="mt-4 p-4 bg-slate-800 rounded-lg border border-slate-700 overflow-x-auto">
            <p className="text-slate-400 text-sm mb-3">Total points: {dataPoints.count}</p>
            <table className="w-full text-left text-sm">
              <thead>
                <tr className="border-b border-slate-600">
                  <th className="pb-2 pr-4 font-semibold">ID</th>
                  <th className="pb-2 pr-4 font-semibold">{collectionName === "arxiv_titles" ? "Title" : "Name"}</th>
                  <th className="pb-2 pr-4 font-semibold">{collectionName === "arxiv_titles" ? "DOI" : "Category"}</th>
                  {collectionName !== "arxiv_titles" && <th className="pb-2 font-semibold">Price</th>}
                </tr>
              </thead>
              <tbody>
                {dataPoints.points.map((pt) => (
                  <tr key={pt.id} className="border-b border-slate-700">
                    <td className="py-2 pr-4 text-slate-300">{pt.id}</td>
                    <td className="py-2 pr-4 text-slate-200 max-w-md truncate" title={String(pt.payload?.title ?? pt.payload?.name ?? "")}>
                      {String(pt.payload?.title ?? pt.payload?.name ?? "—")}
                    </td>
                    <td className="py-2 pr-4 text-slate-200">{String(pt.payload?.DOI ?? pt.payload?.category ?? "—")}</td>
                    {collectionName !== "arxiv_titles" && (
                      <td className="py-2 text-slate-200">{pt.payload?.price != null ? String(pt.payload.price) : "—"}</td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {/* Search section */}
      <section>
        <h2 className="text-lg font-semibold mb-2">Search</h2>
        {searchByTextEnabled && (
          <>
            <p className="text-slate-400 text-sm mb-2">
              Search by text (e.g. paper title or topic). Results are fast and cached.
            </p>
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="e.g. machine learning transformers"
              className="w-full max-w-xl px-3 py-2 rounded bg-slate-800 border border-slate-600 mb-2 focus:border-emerald-500 focus:outline-none"
            />
            <p className="text-slate-500 text-xs mb-2">Optional: tenant ID (multi-tenant)</p>
            <input
              type="text"
              value={tenantId}
              onChange={(e) => setTenantId(e.target.value)}
              placeholder="tenant_id (leave empty for global)"
              className="w-full max-w-md px-3 py-2 rounded bg-slate-800 border border-slate-600 mb-3 focus:border-emerald-500 focus:outline-none text-sm"
            />
          </>
        )}
        {!searchByTextEnabled && (
          <p className="text-slate-400 text-sm mb-2">
            {vectorSize === 768
              ? "Paste a 768-dim vector (comma or space separated). Set EMBEDDING_SERVICE_URL for text search."
              : `Enter ${vectorSize} numbers. Try a sample below:`}
          </p>
        )}
        {!searchByTextEnabled && sampleVectors.length > 0 && (
          <div className="flex flex-wrap gap-2 mb-2">
            {sampleVectors.map((s, i) => (
              <button
                key={i}
                type="button"
                onClick={() => useSampleVector(s.vector)}
                className="px-2 py-1 text-sm bg-slate-700 rounded hover:bg-slate-600 text-slate-200"
              >
                {s.label}
              </button>
            ))}
          </div>
        )}
        {!searchByTextEnabled && (
          <textarea
            value={searchVector}
            onChange={(e) => setSearchVector(e.target.value)}
            placeholder={vectorSize === 768 ? "Paste 768 numbers…" : "0.2 0.1 0.9 0.7"}
            rows={vectorSize === 768 ? 3 : 1}
            className="w-full max-w-2xl px-3 py-2 rounded bg-slate-800 border border-slate-600 mb-2 focus:border-emerald-500 focus:outline-none font-mono text-sm"
          />
        )}
        <button
          onClick={doSearch}
          disabled={anyLoading}
          className="px-4 py-2 bg-blue-600 rounded hover:bg-blue-500 disabled:opacity-50 font-medium"
        >
          {searchLoading ? "Searching…" : "Search"}
        </button>
        {searchResults && (
          <div className="mt-4 p-4 bg-slate-800 rounded-lg border border-slate-700">
            <p className="text-slate-400 text-sm mb-2">
              Found {searchResults.results?.length ?? 0} result(s)
            </p>
            <pre className="p-3 bg-slate-900 rounded text-sm overflow-auto text-slate-300">
              {JSON.stringify(searchResults, null, 2)}
            </pre>
          </div>
        )}
      </section>

      {error && (
        <div
          className="mt-6 p-4 bg-red-900/30 border border-red-700 rounded text-red-200"
          role="alert"
        >
          <strong>Error:</strong> {error}
        </div>
      )}
    </main>
  );
}
