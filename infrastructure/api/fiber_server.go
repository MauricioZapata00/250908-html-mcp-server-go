package api

import (
	"context"
	"html-mcp-server-go/application/usecase"
	"html-mcp-server-go/domain/model"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type FiberServer struct {
	app        *fiber.App
	fetchUseCase *usecase.FetchWebContentUseCase
}

func NewFiberServer(fetchUseCase *usecase.FetchWebContentUseCase) *FiberServer {
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	// Middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept",
	}))

	server := &FiberServer{
		app:          app,
		fetchUseCase: fetchUseCase,
	}

	// Setup routes
	server.setupRoutes()

	return server
}

func (s *FiberServer) setupRoutes() {
	// Health check endpoint
	s.app.Get("/health", s.healthHandler)

	// API routes
	api := s.app.Group("/api")
	api.Post("/fetch", s.fetchHandler)
}

func (s *FiberServer) healthHandler(c *fiber.Ctx) error {
	response := model.HealthResponse{
		Status:  "healthy",
		Version: "1.0.0",
	}
	return c.JSON(response)
}

func (s *FiberServer) fetchHandler(c *fiber.Ctx) error {
	var request model.FetchRequest

	// Parse request body
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	// Set defaults
	if request.TimeoutSeconds <= 0 {
		request.TimeoutSeconds = 30
	}
	if request.UserAgent == "" {
		request.UserAgent = "html-mcp-server-go/1.0.0"
	}
	request.FollowRedirects = true // Default to true for API
	request.ExtractTextOnly = true // Default to true for API

	// Execute use case
	ctx := context.Background()
	content, err := s.fetchUseCase.Execute(ctx, request)
	if err != nil {
		if domainErr, ok := err.(*model.DomainError); ok {
			switch domainErr.Code {
			case model.ErrorCodeInvalidURL:
				return fiber.NewError(fiber.StatusBadRequest, domainErr.Message)
			case model.ErrorCodeTimeout:
				return fiber.NewError(fiber.StatusRequestTimeout, domainErr.Message)
			default:
				return fiber.NewError(fiber.StatusInternalServerError, domainErr.Message)
			}
		}
		return fiber.NewError(fiber.StatusInternalServerError, "Internal server error")
	}

	return c.JSON(content)
}

func (s *FiberServer) Listen(addr string) error {
	log.Printf("Fiber server listening on %s", addr)
	log.Printf("Health check available at: http://%s/health", addr)
	log.Printf("Fetch endpoint available at: http://%s/api/fetch", addr)
	return s.app.Listen(addr)
}

func (s *FiberServer) Shutdown() error {
	return s.app.Shutdown()
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	response := fiber.Map{
		"error":   "INTERNAL_ERROR",
		"message": err.Error(),
	}

	// Handle domain-specific errors
	if domainErr, ok := err.(*model.DomainError); ok {
		response["error"] = domainErr.Code
		response["message"] = domainErr.Message
	}

	return c.Status(code).JSON(response)
}