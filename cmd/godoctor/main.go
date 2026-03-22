package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"godoctor/internal/tools/docs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// Client mode
	listTools := flag.Bool("list-tools", false, "List available tools")
	callTool := flag.String("call-tool", "", "Call a tool by name")

	flag.Parse()

	if *listTools {
		runClient(true, "", nil)
	} else if *callTool != "" {
		runClient(false, *callTool, flag.Args())
	} else {
		runServer()
	}
}

func runServer() {
	server := mcp.NewServer(&mcp.Implementation{Name: "godoctor"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "hello_world",
		Description: "Returns 'Hello, MCP world!'",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello, MCP world!"},
			},
		}, nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "read_docs",
		Description: "Reads Go documentation for a package or symbol.",
	}, docs.ReadDocs)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

func runClient(list bool, toolName string, toolArgs []string) {
	client := mcp.NewClient(&mcp.Implementation{Name: "godoctor-client"}, nil)
	transport := &mcp.CommandTransport{Command: exec.Command(os.Args[0])}
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	if list {
		tools, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
		if err != nil {
			log.Fatalf("ListTools failed: %v", err)
		}
		for _, tool := range tools.Tools {
			fmt.Println(tool.Name)
		}
		return
	}

	var arguments map[string]any
	if toolName == "read_docs" {
		if len(toolArgs) < 1 || len(toolArgs) > 2 {
			log.Fatalf("Usage: --call-tool read_docs <package> [<symbol>]")
		}
		pkg := toolArgs[0]
		var symbol string
		if len(toolArgs) > 1 {
			symbol = toolArgs[1]
		}
		if strings.Contains(pkg, ".") && len(toolArgs) == 1 {
			if lastDot := strings.LastIndex(pkg, "."); lastDot != -1 {
				// check if there is a / after the last dot
				if lastSlash := strings.LastIndex(pkg, "/"); lastSlash < lastDot {
					symbol = pkg[lastDot+1:]
					pkg = pkg[:lastDot]
				}
			}
		}
		
		argMap := map[string]any{"package": pkg}
		if symbol != "" {
			argMap["symbol"] = symbol
		}
		
		// This is a hack to get the arguments into the right format
		// A proper client would build the JSON properly
		argBytes, err := json.Marshal(argMap)
		if err != nil {
			log.Fatalf("Failed to marshal arguments: %v", err)
		}
		if err := json.Unmarshal(argBytes, &arguments); err != nil {
			log.Fatalf("Failed to unmarshal arguments: %v", err)
		}
	} else if len(toolArgs) > 0 {
		if err := json.Unmarshal([]byte(toolArgs[0]), &arguments); err != nil {
			log.Fatalf("Failed to parse tool arguments as JSON: %v", err)
		}
	}

	params := &mcp.CallToolParams{
		Name:      toolName,
		Arguments: arguments,
	}

	res, err := session.CallTool(context.Background(), params)
	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}

	for _, content := range res.Content {
		if text, ok := content.(*mcp.TextContent); ok {
			fmt.Print(text.Text)
		}
	}
}
