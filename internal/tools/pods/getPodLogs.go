package pods

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type GetLogsInput struct {
	Namespace    string  `json:"namespace"`
	Pod          string  `json:"pod"`
	Container    *string `json:"container,omitempty"`
	TailLines    *int64  `json:"taillines,omitempty"`
	Previous     *bool   `json:"previous,omitempty"`
	SinceSeconds *int64  `json:"sinceseconds,omitempty"`
}

type GetLogsOutput struct {
	Logs      string `json:"logs"`
	Truncated bool   `json:"trunctaed"`
	Container string `json:"container"`
}

const (
	DEFAULT_TAILLINES int64 = 1000
)

var GetLogsInputSchema, _ = jsonschema.For[GetLogsInput](&jsonschema.ForOptions{})

func (p *PodTools) GetLogs(ctx context.Context, _ *mcp.CallToolRequest, input GetLogsInput) (*mcp.CallToolResult, GetLogsOutput, error) {
	if input.Namespace == "" {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: "No namespace provided. Please provide namespace to continue."},
			},
		}, GetLogsOutput{}, nil
	}

	if input.Pod == "" {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: "No pod name provided. Please provide pod name to continue."},
			},
		}, GetLogsOutput{}, nil
	}

	logOptions := &corev1.PodLogOptions{
		TailLines: new(DEFAULT_TAILLINES),
	}

	pod, err := p.client.CoreV1().Pods(input.Namespace).Get(ctx, input.Pod, v1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: "Pod with such namespace/name doesn't exist"},
				},
			}, GetLogsOutput{}, nil
		}

		return &mcp.CallToolResult{}, GetLogsOutput{}, fmt.Errorf("Failed to fetch pod (%w)", err)
	}

	containers := getPodContainersNames(pod)

	if input.Container != nil {
		if !slices.Contains(containers, *input.Container) {

			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("The specified container does not exist. Please specify which container you want to read the logs from - %s", strings.Join(containers, ", ")),
					},
				},
			}, GetLogsOutput{}, nil
		}

		logOptions.Container = *input.Container

	} else {
		if len(containers) == 1 {
			logOptions.Container = containers[0]
		} else {

			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("The pod has more than 1 container. Please specify which container you want to read the logs from - %s", strings.Join(containers, ", ")),
					},
				},
			}, GetLogsOutput{}, nil
		}
	}

	if input.TailLines != nil {
		logOptions.TailLines = input.TailLines
	}

	if input.Previous != nil {
		logOptions.Previous = *input.Previous
	}

	if input.SinceSeconds != nil {
		logOptions.SinceSeconds = input.SinceSeconds
	}

	stream, err := p.client.CoreV1().Pods(input.Namespace).GetLogs(input.Pod, logOptions).Stream(ctx)
	if err != nil {
		return &mcp.CallToolResult{}, GetLogsOutput{}, errors.New("Failed to read logs")
	}
	defer stream.Close()

	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, stream)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Failed to load logs in buffer"},
			},
		}, GetLogsOutput{}, nil
	}

	logs := buf.String()
	truncated := false
	if len(logs) == int(*logOptions.TailLines) {
		truncated = true
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: "Fetched logs successfully"},
		},
	}, GetLogsOutput{Logs: logs, Truncated: truncated, Container: logOptions.Container}, nil
}
