package main

import (
	"context"
	"log"
	"time"

	"githib.com/Velin-Todorov/k8s-mcp/internal/kube"
	"githib.com/Velin-Todorov/k8s-mcp/internal/tools/pods"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ongoingCtx, cancelFn := context.WithCancel(context.Background())

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "k8s-manager",
		Version: "1.0.0-1",
	}, nil)

	k8sClient := kube.NewClient()

	podTools := pods.NewPodTools(k8sClient)
	podTools.Register(server)

	if err := server.Run(ongoingCtx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

	cancelFn()
	time.Sleep(5 * time.Second)
}
