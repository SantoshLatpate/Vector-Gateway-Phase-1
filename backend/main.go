package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/qdrant/go-client/qdrant"
)

const defaultVectorSize = 768

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	VectorDB  string    `json:"vector_db"`
}

type SearchRequest struct {
	Query    *string   `json:"query,omitempty"`     // search by text (converted to vector via embedding service)
	Vector   []float32 `json:"vector,omitempty"`    // or provide vector directly
	TenantID *string   `json:"tenant_id,omitempty"` // multi-tenant: filter by tenant
	Limit    *int      `json:"limit,omitempty"`
}

type SearchResult struct {
	ID      string                 `json:"id"`
	Score   float32                `json:"score"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

var (
	qdrantClient   *qdrant.Client
	collection     string
	vectorSize     int
	embeddingURL   string
	embeddingCache sync.Map // map[string][]float32, key = query text
	httpClient     = &http.Client{Timeout: 15 * time.Second}
)

func main() {
	host := getEnv("VECTOR_DB_HOST", "localhost")
	port, _ := strconv.Atoi(getEnv("VECTOR_DB_PORT", "6334"))
	collection = getEnv("COLLECTION_NAME", "arxiv_titles")
	if v, err := strconv.Atoi(getEnv("VECTOR_SIZE", "768")); err == nil && v > 0 {
		vectorSize = v
	} else {
		vectorSize = defaultVectorSize
	}
	embeddingURL = getEnv("EMBEDDING_SERVICE_URL", "")

	ctx := context.Background()
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		// Start server anyway; health will report vector_db: disconnected
		qdrantClient = nil
	} else {
		qdrantClient = client
		defer client.Close()
		ensureCollection(ctx)
	}

	r := chi.NewRouter()
	r.Use(corsMiddleware)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.AllowContentType("application/json"))

	r.Get("/health", healthHandler)
	r.Get("/api/config", configHandler)
	r.Post("/api/search", searchHandler)
	r.Post("/api/seed", seedHandler)
	r.Get("/api/sample-vectors", sampleVectorsHandler)
	r.Get("/api/data", listDataHandler)

	http.ListenAndServe(":8080", r)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func ensureCollection(ctx context.Context) {
	if qdrantClient == nil {
		return
	}
	collections, err := qdrantClient.ListCollections(ctx)
	if err != nil {
		return
	}
	for _, c := range collections {
		if c == collection {
			return
		}
	}
	segNum := uint64(2)
	size := uint64(vectorSize)
	_ = qdrantClient.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     size,
			Distance: qdrant.Distance_Cosine,
		}),
		OptimizersConfig: &qdrant.OptimizersConfigDiff{
			DefaultSegmentNumber: &segNum,
		},
	})
	if vectorSize == 4 {
		seedDemoData(ctx)
	}
}

// sampleData is a larger set of points for testing (products with 4D vectors).
func sampleData() []*qdrant.PointStruct {
	return []*qdrant.PointStruct{
		{Id: qdrant.NewIDNum(1), Vectors: qdrant.NewVectors(0.12, 0.34, 0.56, 0.78), Payload: qdrant.NewValueMap(map[string]any{"name": "Wireless Mouse", "category": "Electronics", "price": 29.99})},
		{Id: qdrant.NewIDNum(2), Vectors: qdrant.NewVectors(0.22, 0.44, 0.52, 0.71), Payload: qdrant.NewValueMap(map[string]any{"name": "USB-C Hub", "category": "Electronics", "price": 49.99})},
		{Id: qdrant.NewIDNum(3), Vectors: qdrant.NewVectors(0.31, 0.28, 0.61, 0.55), Payload: qdrant.NewValueMap(map[string]any{"name": "Desk Lamp", "category": "Home", "price": 34.99})},
		{Id: qdrant.NewIDNum(4), Vectors: qdrant.NewVectors(0.45, 0.67, 0.23, 0.89), Payload: qdrant.NewValueMap(map[string]any{"name": "Running Shoes", "category": "Sports", "price": 89.99})},
		{Id: qdrant.NewIDNum(5), Vectors: qdrant.NewVectors(0.55, 0.41, 0.38, 0.62), Payload: qdrant.NewValueMap(map[string]any{"name": "Yoga Mat", "category": "Sports", "price": 24.99})},
		{Id: qdrant.NewIDNum(6), Vectors: qdrant.NewVectors(0.18, 0.72, 0.84, 0.33), Payload: qdrant.NewValueMap(map[string]any{"name": "Coffee Maker", "category": "Home", "price": 79.99})},
		{Id: qdrant.NewIDNum(7), Vectors: qdrant.NewVectors(0.67, 0.19, 0.45, 0.91), Payload: qdrant.NewValueMap(map[string]any{"name": "Bluetooth Headphones", "category": "Electronics", "price": 59.99})},
		{Id: qdrant.NewIDNum(8), Vectors: qdrant.NewVectors(0.29, 0.53, 0.77, 0.41), Payload: qdrant.NewValueMap(map[string]any{"name": "Backpack", "category": "Accessories", "price": 44.99})},
		{Id: qdrant.NewIDNum(9), Vectors: qdrant.NewVectors(0.81, 0.36, 0.22, 0.68), Payload: qdrant.NewValueMap(map[string]any{"name": "Water Bottle", "category": "Accessories", "price": 19.99})},
		{Id: qdrant.NewIDNum(10), Vectors: qdrant.NewVectors(0.42, 0.58, 0.91, 0.15), Payload: qdrant.NewValueMap(map[string]any{"name": "Notebook Set", "category": "Office", "price": 12.99})},
		{Id: qdrant.NewIDNum(11), Vectors: qdrant.NewVectors(0.63, 0.25, 0.48, 0.72), Payload: qdrant.NewValueMap(map[string]any{"name": "Standing Desk", "category": "Office", "price": 249.99})},
		{Id: qdrant.NewIDNum(12), Vectors: qdrant.NewVectors(0.15, 0.88, 0.39, 0.54), Payload: qdrant.NewValueMap(map[string]any{"name": "Dumbbells", "category": "Sports", "price": 39.99})},
		{Id: qdrant.NewIDNum(13), Vectors: qdrant.NewVectors(0.74, 0.51, 0.63, 0.27), Payload: qdrant.NewValueMap(map[string]any{"name": "Keyboard", "category": "Electronics", "price": 99.99})},
		{Id: qdrant.NewIDNum(14), Vectors: qdrant.NewVectors(0.33, 0.62, 0.18, 0.85), Payload: qdrant.NewValueMap(map[string]any{"name": "Throw Pillow", "category": "Home", "price": 22.99})},
		{Id: qdrant.NewIDNum(15), Vectors: qdrant.NewVectors(0.59, 0.47, 0.71, 0.44), Payload: qdrant.NewValueMap(map[string]any{"name": "Phone Stand", "category": "Accessories", "price": 14.99})},
		{Id: qdrant.NewIDNum(16), Vectors: qdrant.NewVectors(0.26, 0.39, 0.82, 0.61), Payload: qdrant.NewValueMap(map[string]any{"name": "Monitor Arm", "category": "Office", "price": 69.99})},
		{Id: qdrant.NewIDNum(17), Vectors: qdrant.NewVectors(0.48, 0.73, 0.35, 0.52), Payload: qdrant.NewValueMap(map[string]any{"name": "Resistance Bands", "category": "Sports", "price": 18.99})},
		{Id: qdrant.NewIDNum(18), Vectors: qdrant.NewVectors(0.91, 0.14, 0.57, 0.76), Payload: qdrant.NewValueMap(map[string]any{"name": "Webcam", "category": "Electronics", "price": 74.99})},
		{Id: qdrant.NewIDNum(19), Vectors: qdrant.NewVectors(0.37, 0.65, 0.29, 0.93), Payload: qdrant.NewValueMap(map[string]any{"name": "Desk Organizer", "category": "Office", "price": 27.99})},
		{Id: qdrant.NewIDNum(20), Vectors: qdrant.NewVectors(0.52, 0.41, 0.88, 0.34), Payload: qdrant.NewValueMap(map[string]any{"name": "Smart Watch", "category": "Electronics", "price": 149.99})},
	}
}

func seedDemoData(ctx context.Context) {
	wait := true
	_, _ = qdrantClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Wait:           &wait,
		Points:         sampleData(),
	})
}

func seedHandler(w http.ResponseWriter, r *http.Request) {
	if qdrantClient == nil {
		http.Error(w, `{"error":"vector database not available"}`, http.StatusServiceUnavailable)
		return
	}
	if vectorSize != 4 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "seed only supported for 4D collection; use VECTOR_SIZE=4 and COLLECTION_NAME=vectors"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	wait := true
	_, err := qdrantClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Wait:           &wait,
		Points:         sampleData(),
	})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{"message": "Loaded 20 sample points", "count": 20})
}

func listDataHandler(w http.ResponseWriter, r *http.Request) {
	if qdrantClient == nil {
		http.Error(w, `{"error":"vector database not available"}`, http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	limit := uint32(100)
	points, err := qdrantClient.Scroll(ctx, &qdrant.ScrollPoints{
		CollectionName: collection,
		Limit:         &limit,
		WithPayload:   qdrant.NewWithPayloadInclude(),
	})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	items := make([]map[string]interface{}, 0, len(points))
	for _, p := range points {
		id := ""
		if p.Id != nil {
			if u := p.Id.GetUuid(); u != "" {
				id = u
			} else {
				id = strconv.FormatUint(p.Id.GetNum(), 10)
			}
		}
		items = append(items, map[string]interface{}{
			"id":      id,
			"payload": payloadToMap(p.GetPayload()),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"count": len(items), "points": items})
}

func sampleVectorsHandler(w http.ResponseWriter, r *http.Request) {
	if vectorSize == 4 {
		examples := []struct {
			Label  string    `json:"label"`
			Vector []float32 `json:"vector"`
		}{
			{Label: "Electronics (e.g. mouse, keyboard)", Vector: []float32{0.12, 0.34, 0.56, 0.78}},
			{Label: "Sports (e.g. shoes, yoga)", Vector: []float32{0.45, 0.67, 0.23, 0.89}},
			{Label: "Office (e.g. desk, notebook)", Vector: []float32{0.42, 0.58, 0.91, 0.15}},
			{Label: "Home (e.g. lamp, coffee)", Vector: []float32{0.31, 0.28, 0.61, 0.55}},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"vector_size": 4, "sample_vectors": examples})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"vector_size":    vectorSize,
		"sample_vectors": []any{},
		"hint":           "Use an embedding API (e.g. InstructorXL) to get a 768-dim vector from text, or paste 768 numbers.",
	})
}

func configHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"vector_size":           vectorSize,
		"collection":            collection,
		"embedding_configured":  embeddingURL != "",
		"search_by_text":        embeddingURL != "",
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	vectorDB := "disconnected"
	if qdrantClient != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if _, err := qdrantClient.HealthCheck(ctx); err == nil {
			vectorDB = "connected"
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC(),
		Service:   "vector-gateway",
		VectorDB:  vectorDB,
	})
}

// getEmbedding returns a vector for the given text using the embedding service. Uses cache for speed.
func getEmbedding(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, nil
	}
	if v, ok := embeddingCache.Load(text); ok {
		return v.([]float32), nil
	}
	if embeddingURL == "" {
		return nil, nil
	}
	body, _ := json.Marshal(map[string]string{"text": text})
	req, err := http.NewRequestWithContext(ctx, "POST", embeddingURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}
	var out struct {
		Vector []float32 `json:"vector"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Vector) != vectorSize {
		return nil, nil
	}
	embeddingCache.Store(text, out.Vector)
	return out.Vector, nil
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	if qdrantClient == nil {
		http.Error(w, `{"error":"vector database not available"}`, http.StatusServiceUnavailable)
		return
	}

	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	var queryVec []float32
	if req.Query != nil && *req.Query != "" {
		if embeddingURL == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "search by text requires EMBEDDING_SERVICE_URL to be set (HTTP POST with {\"text\":\"...\"} -> {\"vector\":[...]}",
			})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		vec, err := getEmbedding(ctx, *req.Query)
		cancel()
		if err != nil || vec == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{"error": "embedding service failed or returned invalid vector"})
			return
		}
		queryVec = vec
	} else if len(req.Vector) == vectorSize {
		queryVec = make([]float32, len(req.Vector))
		copy(queryVec, req.Vector)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "provide either \"query\" (text) or \"vector\" (" + strconv.Itoa(vectorSize) + " dimensions)",
		})
		return
	}

	limit := 10
	if req.Limit != nil && *req.Limit > 0 && *req.Limit <= 50 {
		limit = *req.Limit
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	qp := &qdrant.QueryPoints{
		CollectionName: collection,
		Query:          qdrant.NewQuery(queryVec...),
		WithPayload:    qdrant.NewWithPayloadInclude(),
		Limit:          ptr(uint64(limit)),
	}
	if req.TenantID != nil && *req.TenantID != "" {
		qp.Filter = &qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewMatchKeyword("tenant_id", *req.TenantID)},
		}
	}
	points, err := qdrantClient.Query(ctx, qp)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	results := make([]SearchResult, 0, len(points))
	for _, p := range points {
		id := ""
		if p.Id != nil {
			if u := p.Id.GetUuid(); u != "" {
				id = u
			} else {
				id = strconv.FormatUint(p.Id.GetNum(), 10)
			}
		}
		payload := payloadToMap(p.GetPayload())
		results = append(results, SearchResult{ID: id, Score: p.Score, Payload: payload})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(SearchResponse{Results: results})
}

func payloadToMap(p map[string]*qdrant.Value) map[string]interface{} {
	if p == nil || len(p) == 0 {
		return nil
	}
	m := make(map[string]interface{})
	for k, v := range p {
		if v != nil {
			m[k] = valueToInterface(v)
		}
	}
	return m
}

func valueToInterface(v *qdrant.Value) interface{} {
	if v == nil {
		return nil
	}
	switch x := v.Kind.(type) {
	case *qdrant.Value_IntegerValue:
		return x.IntegerValue
	case *qdrant.Value_DoubleValue:
		return x.DoubleValue
	case *qdrant.Value_StringValue:
		return x.StringValue
	case *qdrant.Value_BoolValue:
		return x.BoolValue
	case *qdrant.Value_ListValue:
		out := make([]interface{}, len(x.ListValue.Values))
		for i, e := range x.ListValue.Values {
			out[i] = valueToInterface(e)
		}
		return out
	default:
		return nil
	}
}

func ptr(u uint64) *uint64 { return &u }
