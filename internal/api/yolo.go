package api

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"net/http"
	"time"

	"golang.org/x/image/draw"

	"github.com/nurbol/triton-inference-service/internal/metrics"
	"github.com/nurbol/triton-inference-service/pkg/grpc/inference"
)

// handleYOLOInference accepts an image file, resizes it to 640x640,
// converts to NCHW float32 [1, 3, 640, 640], and sends to Triton.
func (s *Server) handleYOLOInference(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	status := "success"
	defer func() {
		metrics.InferenceDuration.WithLabelValues("yolo", status).Observe(time.Since(start).Seconds())
		metrics.InferenceRequests.WithLabelValues("yolo", status).Inc()
	}()

	if r.Method != http.MethodPost {
		status = "error"
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse Multipart Form
	// Limit upload size to 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		status = "error"
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		status = "error"
		http.Error(w, "Missing 'image' field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 2. Decode Image
	img, _, err := image.Decode(file)
	if err != nil {
		status = "error"
		http.Error(w, "Failed to decode image: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 3. Preprocess (Resize & Normalize)
	// Target dimensions for standard YOLOv8
	const width, height = 640, 640
	
	// Create a new RGBA image of target size
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Resize using high-quality resampling (CatmullRom)
	draw.CatmullRom.Scale(dst, dst.Rect, img, img.Bounds(), draw.Over, nil)

	// Convert to float32 planar (NCHW) [1, 3, 640, 640]
	// and normalize pixel values to [0, 1]
	inputBytes := make([]byte, width*height*3*4) // 4 bytes per float32
	buf := bytes.NewBuffer(inputBytes[:0]) // Use buffer for easier writing

	// Iterate over channels (Planar: R, then G, then B)
	// We need 3 separate loops or write into offsets
	// Let's write directly to binary buffer
	
	// Better approach for NCHW: 
	// Construct the flat []float32 array first
	
	planarData := make([]float32, 3*width*height)
	pixels := dst.Pix // internal buffer is R, G, B, A packed

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			idx := (y*width + x) * 4 // 4 bytes per pixel in RGBA
			// R
			planarData[(0*height+y)*width+x] = float32(pixels[idx]) / 255.0
			// G
			planarData[(1*height+y)*width+x] = float32(pixels[idx+1]) / 255.0
			// B
			planarData[(2*height+y)*width+x] = float32(pixels[idx+2]) / 255.0
		}
	}

	// Convert float32 array to little-endian bytes
	for _, v := range planarData {
		err := binary.Write(buf, binary.LittleEndian, v)
		if err != nil {
			status = "error"
			http.Error(w, "Encoding failed", http.StatusInternalServerError)
			return
		}
	}
	
	rawInput := buf.Bytes()
	
	// 4. Construct Triton Request
	modelName := "yolo" 
	modelVersion := "" // Use default
	
	// YOLOv8 usually expects input name "images"
	inputName := "images"
	
	inputs := []*inference.ModelInferRequest_InferInputTensor{
		{
			Name:     inputName,
			Datatype: "FP32",
			Shape:    []int64{1, 3, int64(height), int64(width)},
		},
	}
	
	// We assume we want all output tensors (usually "output0")
	// If needed, we can specify. For now, let's ask for "output0".
	outputs := []*inference.ModelInferRequest_InferRequestedOutputTensor{
		{
			Name: "output0",
		},
	}

	// 5. Send to Triton
	resp, err := s.tritonClient.ModelInfer(r.Context(), modelName, modelVersion, inputs, outputs, [][]byte{rawInput})
	if err != nil {
		status = "error"
		http.Error(w, "Triton Inference failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 6. Return Response
	// For now, return the raw output tensors. The client would need to post-process 
	// (NMS, binding boxes) locally or we implement it here.
	// Implementing bare-bones JSON response of the raw output.
	w.Header().Set("Content-Type", "application/json")
	
	// We need to parse the RawOutputContents if we want to return JSON numbers
	// But usually for high perf we return the binary or we just return the Triton response structure
	// which contains RawOutputContents.
	// For easier debugging, let's clear the raw contents from JSON if it's too huge, 
	// or assume the user can handle base64.
	
	// Important: The generated proto JSON marshaller might not include RawOutputContents 
	// if we just Marshal `resp`.
	// Let's ensure we return something usable.
	
	// NOTE: Parsing the output tensor (84x8400 boxes) into JSON is heavy.
	// Let's just return the metadata + base64 raw buffer for now as per generated struct.
	
	// Just for demonstration, if parsing is expected:
	// We would read `resp.RawOutputContents[0]`, convert float32s, apply NMS.
	// The prompt asked to "send it to Triton", doesn't explicitly say "implement NMS".
	// So returning the Triton response is sufficient for the "Gateway" pattern.
	
	// Just strip raw input contents if we accidentally echoed anything (we didn't).
	
	// Using standard JSON encoder
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		status = "error"
	}
}
