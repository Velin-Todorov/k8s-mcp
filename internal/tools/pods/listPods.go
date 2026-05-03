package pods

import (
	"context"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Phase     string `json:"phase"`
	Node      string `json:"node"`
}

type ListPodsInput struct {
	Namespace *string `json:"namespace,omitempty" jsonscheme:"the namespace from which you want the pods"`
}

var ListPodsToolInputSchema, _ = jsonschema.For[ListPodsInput](&jsonschema.ForOptions{})

type ListPodsOutput struct {
	Pods []PodInfo `json:"pods"`
}

func (p *PodTools) ListPods(ctx context.Context, _ *mcp.CallToolRequest, input ListPodsInput) (*mcp.CallToolResult, ListPodsOutput, error) {
	options := metav1.ListOptions{}
	namespace := ""
	if input.Namespace != nil {
		namespace = *input.Namespace
	}

	pods, err := p.client.CoreV1().Pods(namespace).List(ctx, options)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("Failed to fetch pods (%v)", err)},
			},
		}, ListPodsOutput{}, err
	}

	return &mcp.CallToolResult{
		IsError: false,
		Content: []mcp.Content{
			&mcp.TextContent{Text: "Fetched pods successfully"},
		},
	}, ListPodsOutput{Pods: transformPodsToPodInfo(pods)}, nil
}
