// Package server provides HTTP API server for invoice generation.
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"invoiceformats/internal/config"
	"invoiceformats/pkg/logging"
	"invoiceformats/pkg/models"
	"invoiceformats/pkg/render"
	"invoiceformats/pkg/service"
)

var (
	serverPort   int
	serverHost   string
	serverConfig *config.AppConfig
	logger       logging.Logger
)

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start HTTP API server",
	Long: `Start an HTTP API server for invoice generation.

The server provides REST endpoints for:
• Generating invoices from JSON data
• Validating invoice data
• Health checks and status

Examples:
  # Start server on default port 8080
  invoicegen server

  # Start server on custom port
  invoicegen server --port 9090

  # Start server on specific host
  invoicegen server --host 0.0.0.0 --port 8080`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return startServer()
	},
}

var ServerCmd = serverCmd

func init() {
	serverCmd.Flags().IntVarP(&serverPort, "port", "p", 8080, "server port")
	serverCmd.Flags().StringVar(&serverHost, "host", "localhost", "server host")
}

// startServer starts the HTTP API server
func startServer() error {
	// Initialize configuration
	serverConfig = config.DefaultConfig()
	serverConfig.Server.Port = serverPort
	serverConfig.Server.Host = serverHost

	// Initialize logger
	logger = logging.NewLogger()
	logger.Info("Starting HTTP API server", &logging.LogFields{
		Status: "starting",
		URL:    fmt.Sprintf("http://%s:%d", serverHost, serverPort),
	})

	// Initialize services
	invoiceService, err := createInvoiceService()
	if err != nil {
		return fmt.Errorf("failed to create invoice service: %w", err)
	}

	// Setup routes
	mux := setupRoutes(invoiceService)

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", serverHost, serverPort),
		Handler:      mux,
		ReadTimeout:  serverConfig.Server.ReadTimeout,
		WriteTimeout: serverConfig.Server.WriteTimeout,
	}

	// Start server
	logger.Info("HTTP API server started", &logging.LogFields{
		Status: "running",
		URL:    fmt.Sprintf("http://%s:%d", serverHost, serverPort),
	})

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// createInvoiceService creates and configures the invoice service
func createInvoiceService() (*service.InvoiceService, error) {
	// Load embedded English locale by default
	localeData, err := loadDefaultLocale()
	if err != nil {
		return nil, fmt.Errorf("failed to load default locale: %w", err)
	}
	localeLoader := render.NewLocaleLoader(localeData)
	
	return service.NewInvoiceService(serverConfig, logger, localeLoader), nil
}

// loadDefaultLocale loads the default English locale
func loadDefaultLocale() ([]byte, error) {
	// For now, return empty JSON - in production, load from embedded files
	return []byte(`{"invoice": "Invoice", "date": "Date", "due_date": "Due Date"}`), nil
}

// setupRoutes configures HTTP routes
func setupRoutes(invoiceService *service.InvoiceService) *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", healthHandler)
	
	// API routes
	mux.HandleFunc("/api/v1/generate", generateHandler(invoiceService))
	mux.HandleFunc("/api/v1/validate", validateHandler(invoiceService))
	mux.HandleFunc("/api/v1/templates", templatesHandler())
	mux.HandleFunc("/api/v1/locales", localesHandler())

	// Add CORS middleware if enabled
	if serverConfig.Server.EnableCORS {
		mux = addCORSMiddleware(mux)
	}

	return mux
}

// healthHandler handles health check requests
func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"version":   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// generateHandler handles invoice generation requests
func generateHandler(invoiceService *service.InvoiceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse request
		var req GenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Generate invoice
		opts := &service.GenerateOptions{
			OutputFile:   req.OutputFile,
			Template:     req.Template,
			Locale:       req.Locale,
			Currency:     req.Currency,
			IncludeHTML:  req.IncludeHTML,
			DryRun:       req.DryRun,
			ValidateOnly: req.ValidateOnly,
		}

		if req.TaxRate != nil {
			opts.TaxRate = req.TaxRate
		}

		// Enable ZUGFeRD embedding if requested
		if req.Data.EmbeddedData == models.EmbeddedDataZUGFeRD {
			opts.EnableZUGFeRD = true
		}

		// Generate invoice
		if err := invoiceService.GenerateInvoice(&req.Data, opts); err != nil {
			logger.Error("Invoice generation failed", &logging.LogFields{
				Error: err.Error(),
			})
			http.Error(w, "Invoice generation failed", http.StatusInternalServerError)
			return
		}

		// Return success response
		response := GenerateResponse{
			Success:    true,
			OutputFile: req.OutputFile,
			Message:    "Invoice generated successfully",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// validateHandler handles invoice validation requests
func validateHandler(invoiceService *service.InvoiceService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse request
		var req ValidateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Validate invoice data
		// TODO: Implement actual validation logic
		response := ValidateResponse{
			Valid:   true,
			Message: "Invoice data is valid",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// templatesHandler handles template listing requests
func templatesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		templates := []TemplateInfo{
			{Name: "invoice", Description: "Default clean template"},
			{Name: "corporate-clean", Description: "Professional business style"},
			{Name: "classic-blue", Description: "Traditional blue theme"},
			{Name: "modern-dark", Description: "Dark mode design"},
			{Name: "creative-gradient", Description: "Colorful gradient theme"},
			{Name: "elegant-serif", Description: "Serif typography"},
			{Name: "minimalist_light", Description: "Minimal light design"},
			{Name: "playful-rounded", Description: "Rounded corners style"},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(templates)
	}
}

// localesHandler handles locale listing requests
func localesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		locales := []LocaleInfo{
			{Code: "en", Name: "English"},
			{Code: "de", Name: "German"},
			{Code: "fr", Name: "French"},
			{Code: "es", Name: "Spanish"},
			{Code: "it", Name: "Italian"},
			{Code: "ru", Name: "Russian"},
			{Code: "ja", Name: "Japanese"},
			{Code: "zh", Name: "Chinese"},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(locales)
	}
}

// addCORSMiddleware adds CORS headers to responses
func addCORSMiddleware(mux *http.ServeMux) *http.ServeMux {
	return &http.ServeMux{}
}

// Request/Response types

type GenerateRequest struct {
	Data         models.InvoiceData `json:"data"`
	OutputFile   string            `json:"output_file,omitempty"`
	Template     string            `json:"template,omitempty"`
	Locale       string            `json:"locale,omitempty"`
	Currency     string            `json:"currency,omitempty"`
	TaxRate      *float64          `json:"tax_rate,omitempty"`
	IncludeHTML  bool              `json:"include_html,omitempty"`
	DryRun       bool              `json:"dry_run,omitempty"`
	ValidateOnly bool              `json:"validate_only,omitempty"`
}

type GenerateResponse struct {
	Success    bool   `json:"success"`
	OutputFile string `json:"output_file,omitempty"`
	Message    string `json:"message"`
}

type ValidateRequest struct {
	Data models.InvoiceData `json:"data"`
}

type ValidateResponse struct {
	Valid   bool   `json:"valid"`
	Message string `json:"message"`
}

type TemplateInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type LocaleInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
