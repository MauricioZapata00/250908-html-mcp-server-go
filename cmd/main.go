package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"html-mcp-server-go/application/service"
	"html-mcp-server-go/application/usecase"
	"html-mcp-server-go/domain/model"
	"html-mcp-server-go/infrastructure/api"
	"html-mcp-server-go/infrastructure/client"
	"html-mcp-server-go/infrastructure/mcp"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	var (
		mode = flag.String("mode", "auto", "Server mode: mcp, api, or auto")
		port = flag.String("port", "8085", "Port for API server")
	)
	flag.Parse()

	log.Println("Starting HTML MCP Server Go")

	// Initialize dependencies
	fetcher, err := client.NewHybridContentFetcher()
	if err != nil {
		log.Fatalf("Failed to create content fetcher: %v", err)
	}
	defer fetcher.Close()

	fetchService := service.NewContentFetchService(fetcher)
	fetchUseCase := usecase.NewFetchWebContentUseCase(fetchService)

	// Determine mode
	serverMode := determineMode(*mode)
	log.Printf("Running in %s mode", serverMode)

	switch serverMode {
	case "mcp":
		runMcpServer(fetchUseCase)
	case "api":
		runApiServer(fetchUseCase, *port)
	default:
		log.Fatalf("Unknown server mode: %s", serverMode)
	}
}

func determineMode(mode string) string {
	switch mode {
	case "mcp", "api":
		return mode
	case "auto":
		// Auto-detect based on stdin availability
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			// Stdin is available (pipe/redirect), assume MCP mode
			return "mcp"
		}
		// Running in terminal, default to API mode
		log.Println("Auto-detected terminal mode, starting API server")
		log.Println("Use -mode=mcp to run as MCP server")
		return "api"
	default:
		return "api" // Default fallback
	}
}

func runMcpServer(fetchUseCase *usecase.FetchWebContentUseCase) {
	log.Println("Starting MCP server (JSON-RPC over stdin/stdout)")
	
	mcpServer := mcp.NewMcpServer(fetchUseCase)
	ctx := context.Background()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Channel to signal shutdown
	shutdownChan := make(chan bool, 1)

	// Handle stdin in goroutine
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}

			log.Printf("Received MCP request: %s", line)

			// Parse JSON-RPC request
			var rawRequest map[string]interface{}
			if err := json.Unmarshal([]byte(line), &rawRequest); err != nil {
				sendErrorResponse("", -32700, fmt.Sprintf("Parse error: %v", err))
				continue
			}

			// Extract request fields
			id, _ := rawRequest["id"].(string)
			if id == "" {
				if idFloat, ok := rawRequest["id"].(float64); ok {
					id = fmt.Sprintf("%.0f", idFloat)
				}
			}

			method, ok := rawRequest["method"].(string)
			if !ok {
				sendErrorResponse(id, -32600, "Missing method field")
				continue
			}

			var params json.RawMessage
			if rawParams, exists := rawRequest["params"]; exists {
				paramBytes, _ := json.Marshal(rawParams)
				params = paramBytes
			} else {
				params = json.RawMessage("{}")
			}

			// Create MCP request
			mcpRequest := model.McpRequest{
				ID:     id,
				Method: method,
				Params: params,
			}

			// Handle request
			response := mcpServer.HandleRequest(ctx, mcpRequest)

			// Send response
			responseBytes, err := json.Marshal(response)
			if err != nil {
				log.Printf("Failed to marshal response: %v", err)
				sendErrorResponse(id, -32603, "Internal error")
				continue
			}

			fmt.Println(string(responseBytes))
			log.Printf("Sent MCP response for %s", method)
		}

		if err := scanner.Err(); err != nil {
			log.Printf("Error reading from stdin: %v", err)
		}
		
		shutdownChan <- true
	}()

	// Wait for shutdown signal
	select {
	case <-sigChan:
		log.Println("Received shutdown signal")
	case <-shutdownChan:
		log.Println("Stdin closed, shutting down")
	}

	log.Println("MCP server stopped")
}

func runApiServer(fetchUseCase *usecase.FetchWebContentUseCase, port string) {
	log.Printf("Starting Fiber API server on port %s", port)
	
	server := api.NewFiberServer(fetchUseCase)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal, stopping server...")
		if err := server.Shutdown(); err != nil {
			log.Printf("Error during shutdown: %v", err)
		}
	}()

	// Start server
	addr := "0.0.0.0:" + port
	if err := server.Listen(addr); err != nil {
		log.Printf("Server error: %v", err)
	}

	log.Println("API server stopped")
}

func sendErrorResponse(id string, code int, message string) {
	errorResponse := model.McpResponse{
		ID: id,
		Error: &model.McpError{
			Code:    code,
			Message: message,
		},
	}

	responseBytes, _ := json.Marshal(errorResponse)
	fmt.Println(string(responseBytes))
}