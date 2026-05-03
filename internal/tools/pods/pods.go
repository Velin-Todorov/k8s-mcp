package pods

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"k8s.io/client-go/kubernetes"
)

type PodTools struct {
	client *kubernetes.Clientset
}

func NewPodTools(k8sClient *kubernetes.Clientset) *PodTools {
	return &PodTools{
		client: k8sClient,
	}
}

func (p *PodTools) Register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "List pods",
		Description: "lists all pods from all the namespaces that you can access",
		InputSchema: ListPodsToolInputSchema,
	}, p.ListPods)

	mcp.AddTool(server, &mcp.Tool{
		Name: "Get logs from a pod",
		Description: "Get the logs from a container in a pod",
		InputSchema: GetLogsInputSchema,
	}, p.GetLogs)
}


