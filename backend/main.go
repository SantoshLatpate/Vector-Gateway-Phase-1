package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/qdrant/go-client/qdrant"
)

const defaultVectorSize = 4

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	VectorDB  string    `json:"vector_db"`
}

type SearchRequest struct {
	Vector []float32 `json:"vector"`
	Limit  *int      `json:"limit,omitempty"`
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
	qdrantClient *qdrant.Client
	collection   string
)

func main() {
	host := getEnv("VECTOR_DB_HOST", "localhost")
	port, _ := strconv.Atoi(getEnv("VECTOR_DB_PORT", "6334"))
	collection = getEnv("COLLECTION_NAME", "vectors")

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
	r.Post("/api/search", searchHandler)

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
	_ = qdrantClient.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     defaultVectorSize,
			Distance: qdrant.Distance_Dot,
		}),
		OptimizersConfig: &qdrant.OptimizersConfigDiff{
			DefaultSegmentNumber: &segNum,
		},
	})
	seedDemoData(ctx)
}

func seedDemoData(ctx context.Context) {
	wait := true
	points := []*qdrant.PointStruct{
		{
			Id:     qdrant.NewIDNum(1),
			Vectors: qdrant.NewVectors(0.05, 0.61, 0.76, 0.74),
			Payload: qdrant.NewValueMap(map[string]any{"city": "Berlin", "country": "Germany"}),
		},
		{
			Id:     qdrant.NewIDNum(2),
			Vectors: qdrant.NewVectors(0.19, 0.81, 0.75, 0.11),
			Payload: qdrant.NewValueMap(map[string]any{"city": "London", "country": "UK"}),
		},
		{
			Id:     qdrant.NewIDNum(3),
			Vectors: qdrant.NewVectors(0.36, 0.55, 0.47, 0.94),
			Payload: qdrant.NewValueMap(map[string]any{"city": "Paris", "country": "France"}),
		},
	}
	_, _ = qdrantClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Wait:           &wait,
		Points:         points,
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
	if len(req.Vector) != defaultVectorSize {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "vector must have " + strconv.Itoa(defaultVectorSize) + " dimensions",
		})
		return
	}

	limit := 5
	if req.Limit != nil && *req.Limit > 0 && *req.Limit <= 20 {
		limit = *req.Limit
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// NewQuery accepts variadic float32 - convert slice
	queryVec := make([]float32, len(req.Vector))
	copy(queryVec, req.Vector)
	points, err := qdrantClient.Query(ctx, &qdrant.QueryPoints{
		CollectionName: collection,
		Query:          qdrant.NewQuery(queryVec...),
		WithPayload:    qdrant.NewWithPayloadInclude(),
		Limit:          ptr(uint64(limit)),
	})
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
