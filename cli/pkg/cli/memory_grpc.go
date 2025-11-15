package cli

import (
	"context"

	"github.com/cline/grpc-go/cline"
)

// QueryMemory queries the agent's memory for items relevant to the given prompt.
// **NOTE:** This function currently returns a simulated response for demonstration purposes,
// as the backend MemoryService is not yet implemented.
func QueryMemory(ctx context.Context, prompt string) ([]*cline.MemoryItem, error) {
	// Simulate a realistic response based on the ARCHON architecture.
	simulatedMemories := []*cline.MemoryItem{
		{
			Source:  "Repository",
			Content: "Architectural Pattern: For Go CLI applications, use Cobra for command structure and Viper for configuration.",
		},
		{
			Source:  "Semantic",
			Content: "Best Practice: Encapsulate different domains of logic into their own packages to maintain a clean and testable codebase.",
		},
		{
			Source:  "Episodic",
			Content: "Past Task: On a similar task ('add history to cli'), a local SQLite database was a successful choice for simple, persistent storage.",
		},
	}

	return simulatedMemories, nil
}
