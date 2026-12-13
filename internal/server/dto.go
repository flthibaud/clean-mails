package server

// Request and response types of the HTTP API.
// TypeScript types are generated from this file by tygo: run `make gen`.

// HealthResponse is returned by GET /api/health.
type HealthResponse struct {
	Status    string          `json:"status"` // "ok" | "degraded"
	Version   string          `json:"version"`
	Database  bool            `json:"database"`
	Providers ProvidersStatus `json:"providers"`
}

// ProvidersStatus tells which OAuth clients are configured in the environment.
type ProvidersStatus struct {
	Gmail   bool `json:"gmail"`
	Outlook bool `json:"outlook"`
}

// ErrorResponse is the body of every non-2xx JSON response.
type ErrorResponse struct {
	Error string `json:"error"`
}
