package hostbridge

import (
	"context"
	"strings"

	"github.com/cline/grpc-go/cline"
)

// MemoryService provides the server-side implementation for the MemoryService gRPC service.
type MemoryService struct {
	cline.UnimplementedMemoryServiceServer
	verbose bool
	store   []*cline.MemoryItem
}

// NewMemoryService creates a new MemoryService with a pre-populated in-memory store.
func NewMemoryService(verbose bool) *MemoryService {
	return &MemoryService{
		verbose: verbose,
		store: []*cline.MemoryItem{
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
			{
				Source:  "Repository",
				Content: "Architectural Pattern: When building gRPC services in Go, it is standard to define the service in a `.proto` file and then use `protoc` to generate the client and server code.",
			},
		},
	}
}

// Query performs a simple keyword search on the in-memory store.
func (s *MemoryService) Query(ctx context.Context, req *cline.QueryRequest) (*cline.QueryResponse, error) {
	var relevantMemories []*cline.MemoryItem
	keywords := strings.Fields(strings.ToLower(req.Prompt))

	for _, item := range s.store {
		for _, keyword := range keywords {
			if strings.Contains(strings.ToLower(item.Content), keyword) {
				relevantMemories = append(relevantMemories, item)
				break // Avoid adding the same item multiple times
			}
		}
	}

	return &cline.QueryResponse{
		Memories: relevantMemories,
	}, nil
}
