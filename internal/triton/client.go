package triton

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/nurbol/triton-inference-service/internal/config"
	"github.com/nurbol/triton-inference-service/pkg/grpc/inference"
)

type Client struct {
	conn   *grpc.ClientConn
	client inference.GRPCInferenceServiceClient
	cfg    config.TritonConfig
}

func NewClient(cfg config.TritonConfig) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ConnectTimeout)*time.Millisecond)
	defer cancel()

	conn, err := grpc.DialContext(ctx, cfg.URL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to triton: %w", err)
	}

	client := inference.NewGRPCInferenceServiceClient(conn)

	return &Client{
		conn:   conn,
		client: client,
		cfg:    cfg,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) CheckHealth(ctx context.Context) (bool, error) {
	resp, err := c.client.ServerLive(ctx, &inference.ServerLiveRequest{})
	if err != nil {
		return false, err
	}
	return resp.Live, nil
}

func (c *Client) IsReady(ctx context.Context) (bool, error) {
	resp, err := c.client.ServerReady(ctx, &inference.ServerReadyRequest{})
	if err != nil {
		return false, err
	}
	return resp.Ready, nil
}

// ModelInfer is a low-level wrapper around the generated gRPC call.
func (c *Client) ModelInfer(ctx context.Context, modelName, modelVersion string, inputs []*inference.ModelInferRequest_InferInputTensor, outputs []*inference.ModelInferRequest_InferRequestedOutputTensor, rawInputs [][]byte) (*inference.ModelInferResponse, error) {
	req := &inference.ModelInferRequest{
		ModelName:        modelName,
		ModelVersion:     modelVersion,
		Inputs:           inputs,
		Outputs:          outputs,
		RawInputContents: rawInputs,
	}

	return c.client.ModelInfer(ctx, req)
}
