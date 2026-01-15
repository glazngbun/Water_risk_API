package main

import (
	"fmt"
	"log"
	"net/http"

	"water-risk-api/internal/adapters"
	"water-risk-api/internal/config"
	"water-risk-api/internal/estimators"
	"water-risk-api/internal/handlers"
	"water-risk-api/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	fmt.Println("=================================================")
	fmt.Println("Water Risk Assessment API")
	fmt.Println("=================================================")
	fmt.Printf("Mode: %s\n", cfg.EnvironmentMode)
	fmt.Printf("Using Real APIs: %v\n", cfg.UseRealAPIs)

	if cfg.UseRealAPIs {
		fmt.Println("✓ OpenStreetMap Overpass API (Water Bodies)")
		fmt.Println("✓ GeoNames API (Population Data)")
		if cfg.GeoNamesAPIKey == "demo" {
			fmt.Println("⚠️  Using demo GeoNames key (limited requests)")
			fmt.Println("   Get your free key at: https://www.geonames.org/login")
		}

		if cfg.GroqAPIKey != "" {
			fmt.Println("✓ Groq LLM API (AI-Powered Mitigations)")
		} else {
			fmt.Println("⚠️  Groq API key not set - using rule-based mitigations")
			fmt.Println("   Get free API key at: https://console.groq.com/")
		}
	} else {
		fmt.Println("⚠️  Using Mock Data (Set USE_REAL_APIS=true for real data)")
	}
	fmt.Println("=================================================")

	// Initialize adapters with real/mock toggle
	waterBodyAdapter := adapters.NewWaterBodyAdapter(cfg.UseRealAPIs)
	populationAdapter := adapters.NewPopulationAdapter(cfg.UseRealAPIs, cfg.GeoNamesAPIKey)
	landUseAdapter := adapters.NewLandUseAdapter()

	// Initialize services
	locationService := services.NewLocationService(
		waterBodyAdapter,
		populationAdapter,
		landUseAdapter,
	)

	riskEstimator := estimators.NewRiskEstimator()
	llmService := services.NewLLMService(cfg.UseRealAPIs, cfg.GroqAPIKey)

	assessmentService := services.NewAssessmentService(
		locationService,
		riskEstimator,
		llmService,
	)

	// Initialize handlers
	assessmentHandler := handlers.NewAssessmentHandler(assessmentService)

	// Setup routes
	http.HandleFunc("/api/v1/assess", assessmentHandler.HandleAssessment)
	http.HandleFunc("/health", healthCheckHandler)
	http.HandleFunc("/", rootHandler)

	// Start server
	fmt.Printf("\nStarting server on port %s...\n", cfg.Port)
	fmt.Printf("\nEndpoints:\n")
	fmt.Printf("  POST http://localhost:%s/api/v1/assess - Risk assessment\n", cfg.Port)
	fmt.Printf("  GET  http://localhost:%s/health - Health check\n", cfg.Port)
	fmt.Printf("  GET  http://localhost:%s/ - API documentation\n\n", cfg.Port)

	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"water-risk-api"}`))
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	html := `<!DOCTYPE html>
<html>
<head>
    <title>Water Risk Assessment API</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 900px; margin: 0 auto; background: white; padding: 30px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        h1 { color: #2c3e50; border-bottom: 3px solid #3498db; padding-bottom: 10px; }
        code { background: #f4f4f4; padding: 2px 6px; border-radius: 3px; }
        pre { background: #2c3e50; color: #ecf0f1; padding: 15px; border-radius: 5px; overflow-x: auto; }
        .badge { background: #3498db; color: white; padding: 4px 8px; border-radius: 3px; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🌊 Water Pollution Risk Assessment API</h1>
        <p>Real-time API with AI-powered mitigation suggestions using Groq LLM.</p>
        <h2>Features</h2>
        <ul>
            <li>Real-time water body detection (OpenStreetMap)</li>
            <li>Population density analysis (GeoNames)</li>
            <li>Multi-factor risk calculation</li>
            <li>AI-powered mitigation strategies (Groq LLM)</li>
        </ul>
        <h2>Endpoints</h2>
        <p><strong>POST</strong> /api/v1/assess - Assess pollution risk</p>
        <p><strong>GET</strong> /health - Health check</p>
    </div>
</body>
</html>`
	w.Write([]byte(html))
}
