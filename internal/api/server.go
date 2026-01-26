package api

import (
	"encoding/json"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"github.com/nurbol/triton-inference-service/internal/metrics"
	"github.com/nurbol/triton-inference-service/internal/triton"
	"github.com/nurbol/triton-inference-service/pkg/grpc/inference"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	tritonClient *triton.Client
	mux          *http.ServeMux
}

func NewServer(tc *triton.Client) *Server {
	s := &Server{
		tritonClient: tc,
		mux:          http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/health", s.handleHealth)
	s.mux.HandleFunc("/readiness", s.handleReadiness)
	s.mux.HandleFunc("/api/v1/inference/generic", s.handleGenericInference)
	s.mux.HandleFunc("/api/v1/inference/yolo", s.handleYOLOInference)
	s.mux.Handle("/metrics", promhttp.Handler())
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	live, err := s.tritonClient.CheckHealth(r.Context())
	if err != nil {
		http.Error(w, "Triton check failed: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	if !live {
		http.Error(w, "Triton is not live", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	ready, err := s.tritonClient.IsReady(r.Context())
	if err != nil {
		http.Error(w, "Triton check failed: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	if !ready {
		http.Error(w, "Triton is not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Ready"))
}

// InferenceRequest is a simplified JSON representation for generic inference
type InferenceRequest struct {
	ModelName    string                                            `json:"model_name"`
	ModelVersion string                                            `json:"model_version"`
	Inputs       []*inference.ModelInferRequest_InferInputTensor   `json:"inputs"`
	Outputs      []*inference.ModelInferRequest_InferRequestedOutputTensor `json:"outputs"`
	// For simplicity in JSON, we might pass data as specific fields, 
	// but for high perf we usually want raw bytes. 
	// Here we expect the client to assume we are just forwarding metadata 
	// and maybe raw_input_contents are passed differently?
	// To keep it simple: we wont support full generic JSON-to-Tensor here 
	// without a lot of boilerplate. Use RawInputContents if possible.
	// We'll require a specific format for "RawData" which is base64 encoded strings in JSON
	// if we strictly follow JSON.
}

// Simple request wrapper for demonstration
type GenericInferenceRequest struct {
	ModelName string `json:"model_name"`
	Version   string `json:"version"`
	// We will assume 1 input for this simple generic handler or 
	// require the user to construct the complex object.
	// usage: expecting the body to be the raw ModelInferRequest JSON but 
	// that's hard because of protobuf.
}

func (s *Server) handleGenericInference(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	status := "success"
	defer func() {
		metrics.InferenceDuration.WithLabelValues("generic", status).Observe(time.Since(start).Seconds())
		metrics.InferenceRequests.WithLabelValues("generic", status).Inc()
	}()

	if r.Method != http.MethodPost {
		status = "error"
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		status = "error"
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// NOTE: This is a massive simplification. In a real app, 
	// we would map a clean JSON schema to the Protobuf struct.
	// For now, let's assume the user sends a specific JSON structure 
	// that we manually map, OR we just support a "Ping" inference 
	// to a dummy model for this "Minimal" request.
	
	// Real implementation needs to deserialise JSON to `inference.ModelInferRequest`.
	// Since that's generated code, it has JSON tags.
	var req inference.ModelInferRequest
	if err := json.Unmarshal(body, &req); err != nil {
		// Fallback: The generated proto structs often don't Unmarshal standard JSON 
		// well if "emit_defaults" etc is needed, but let's try.
		status = "error"
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := s.tritonClient.ModelInfer(r.Context(), req.ModelName, req.ModelVersion, req.Inputs, req.Outputs, req.RawInputContents)
	if err != nil {
		status = "error"
		http.Error(w, "Inference failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		status = "error"
		// Too late to write header error
	}
}
