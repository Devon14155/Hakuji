package cli

import (
	"context"
	"fmt"

	"github.com/cline/cli/pkg/cli/task"
	"github.com/cline/grpc-go/cline"
)

// QueryMemory queries the agent's memory for items relevant to the given prompt.
func QueryMemory(ctx context.Context, prompt string) ([]*cline.MemoryItem, error) {
	if taskManager == nil {
		return nil, fmt.Errorf("task manager not initialized")
	}

	client := taskManager.GetClient().Memory
	if client == nil {
		return nil, fmt.Errorf("memory service client not available")
	}

	req := &cline.QueryRequest{
		Prompt: prompt,
	}

	resp, err := client.Query(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("memory query failed: %w", err)
	}

	return resp.Memories, nil
}
