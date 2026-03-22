# Go Doctor

Go Doctor is a Model Context Protocol (MCP) server written in Go. It provides tools to interact with your Go environment, such as retrieving documentation for packages and symbols.

## From a User's Perspective

As a user, you can interact with Go Doctor through a client that speaks the Model Context Protocol. The provided `godoctor` binary in the `bin` directory can act as both a server and a client.

### Running the Server

To run the Go Doctor server, simply execute the binary:

```sh
./bin/godoctor
```

The server will start and listen for connections on standard I/O.

### Using the Client

To use the client, you will need to open another terminal. The client can be used to list available tools and call them.

**List Available Tools**

To see the tools that Go Doctor provides, run:

```sh
./bin/godoctor --list-tools
```

This will output:

```
hello_world
read_docs
```

**Calling Tools**

You can call any of the available tools using the `--call-tool` flag.

*   **hello_world**: A simple tool to check if the server is running.

    ```sh
    ./bin/godoctor --call-tool hello_world
    ```

    Output:
    ```
    Hello, MCP world!
    ```

*   **read_docs**: Retrieves documentation for a Go package or symbol.

    To get documentation for a package:
    ```sh
    ./bin/godoctor --call-tool read_docs <package_name>
    ```
    Example:
    ```sh
    ./bin/godoctor --call-tool read_docs fmt
    ```

    To get documentation for a symbol within a package:
    ```sh
    ./bin/godoctor --call-tool read_docs <package_name>.<symbol_name>
    ```
    Example:
    ```sh
    ./bin/godoctor --call-tool read_docs fmt.Println
    ```

    You can also get documentation for third-party packages:
    ```sh
    ./bin/godoctor --call-tool read_docs github.com/modelcontextprotocol/go-sdk/mcp
    ```

## From a Developer's Perspective

As a developer, you can build upon Go Doctor to add new tools or integrate it into your own applications.

### Building the Project

To build the project, you need to have Go installed. Then, run the following command from the root of the project:

```sh
go build -o bin/godoctor cmd/godoctor/main.go
```

This will create the `godoctor` binary in the `bin` directory.

### Project Structure

*   `cmd/godoctor/main.go`: The main entry point for the application. It contains the server and client logic.
*   `internal/tools/`: This directory contains the implementation of the tools.
    *   `internal/tools/docs/docs.go`: Implementation of the `read_docs` tool.
*   `go.mod`, `go.sum`: Go module files.
*   `bin/`: Contains the compiled binary.
*   `GEMINI.md`: Contains project-specific guidelines.

### Adding a New Tool

To add a new tool to Go Doctor, you need to:

1.  Create a new package in the `internal/tools/` directory (e.g., `internal/tools/mytool/`).
2.  Implement the tool's logic in a new `.go` file within the package you created. The function should have the signature `func(context.Context, *mcp.CallToolRequest, MyToolArgs) (*mcp.CallToolResult, any, error)`.
3.  Register the new tool in `cmd/godoctor/main.go` within the `runServer` function, using `mcp.AddTool`.

For example:

```go
// In internal/tools/mytool/mytool.go
package mytool

import (
    "context"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type MyToolArgs struct {
    // ... your arguments here
}

func MyToolFunc(ctx context.Context, req *mcp.CallToolRequest, args MyToolArgs) (*mcp.CallToolResult, any, error) {
    // ... your tool logic here
    return &mcp.CallToolResult{
        Content: []mcp.Content{
            &mcp.TextContent{Text: "Result from my tool!"},
        },
    }, nil, nil
}
```

```go
// In cmd/godoctor/main.go
import "godoctor/internal/tools/mytool"
// ...

func runServer() {
    // ... (existing tool registrations)

    mcp.AddTool(server, &mcp.Tool{
        Name:        "my_tool",
        Description: "My new tool.",
    }, mytool.MyToolFunc)

    // ...
}
```

After adding the tool, rebuild the project, and the new tool will be available.
