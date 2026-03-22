package docs

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadDocsArgs struct {
	Package string `json:"package" jsonschema:"the package to document"`
	Symbol  string `json:"symbol,omitempty" jsonschema:"the symbol to document"`
}

func ReadDocs(ctx context.Context, req *mcp.CallToolRequest, args ReadDocsArgs) (*mcp.CallToolResult, any, error) {
	var cmdArgs []string
	if args.Symbol != "" {
		cmdArgs = []string{args.Package, args.Symbol}
	} else {
		cmdArgs = []string{args.Package}
	}

	cmd := exec.Command("go", "doc", "-all")
	cmd.Args = append(cmd.Args, cmdArgs...)

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, nil, fmt.Errorf("error executing go doc: %v\n%s", err, stderr.String())
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: out.String()},
		},
	}, nil, nil
}
