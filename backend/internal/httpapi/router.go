package httpapi

import (
	"net/http"

	authhandler "github.com/crucible/crucible/internal/httpapi/auth"
	dashhandler "github.com/crucible/crucible/internal/httpapi/dashboard"
	labhandler "github.com/crucible/crucible/internal/httpapi/lab"
	"github.com/crucible/crucible/internal/httpapi/middleware"
	reviewhandler "github.com/crucible/crucible/internal/httpapi/review"
	settingshandler "github.com/crucible/crucible/internal/httpapi/settings"

	appauth "github.com/crucible/crucible/internal/app/auth"
	mapshandler "github.com/crucible/crucible/internal/httpapi/maps"
	trackshandler "github.com/crucible/crucible/internal/httpapi/tracks"
)

// NewRouter creates and returns the HTTP handler with all routes registered.
func NewRouter(authHandler *authhandler.Handler, authSvc *appauth.Service, mapsH *mapshandler.Handler, tracksH *trackshandler.Handler, dashH *dashhandler.Handler, settingsH *settingshandler.Handler, labH *labhandler.Handler, reviewH *reviewhandler.Handler, corsOrigin string) http.Handler {
	mux := http.NewServeMux()

	// Internal health check
	mux.HandleFunc("GET /health", handleHealth)

	// Auth routes
	limiter := middleware.NewRateLimiter(20)

	mux.Handle("POST /api/v1/auth/signup", limiter.Limit(http.HandlerFunc(authHandler.Signup)))
	mux.Handle("POST /api/v1/auth/login", limiter.Limit(http.HandlerFunc(authHandler.Login)))
	mux.Handle("POST /api/v1/auth/logout", middleware.RequireAuth(authSvc)(http.HandlerFunc(authHandler.Logout)))
	mux.Handle("GET /api/v1/auth/me", middleware.RequireAuth(authSvc)(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/v1/auth/onboarding/complete", middleware.RequireAuth(authSvc)(http.HandlerFunc(authHandler.CompleteOnboarding)))

	// Map routes
	requireAuth := middleware.RequireAuth(authSvc)
	mux.Handle("GET /api/v1/maps/active", requireAuth(http.HandlerFunc(mapsH.GetActiveMap)))
	mux.Handle("GET /api/v1/skills/{id}", requireAuth(http.HandlerFunc(mapsH.GetSkillDetail)))

	// Track routes
	mux.Handle("GET /api/v1/tracks", requireAuth(http.HandlerFunc(tracksH.ListTracks)))
	mux.Handle("GET /api/v1/tracks/{id}", requireAuth(http.HandlerFunc(tracksH.GetTrack)))
	mux.Handle("POST /api/v1/tracks/{id}/enroll", requireAuth(http.HandlerFunc(tracksH.EnrollInTrack)))
	mux.Handle("GET /api/v1/tracks/{id}/current-week", requireAuth(http.HandlerFunc(tracksH.GetCurrentWeek)))
	mux.Handle("GET /api/v1/lessons/{id}", requireAuth(http.HandlerFunc(tracksH.GetLesson)))
	mux.Handle("POST /api/v1/lessons/{id}/complete", requireAuth(http.HandlerFunc(tracksH.CompleteLesson)))
	mux.Handle("POST /api/v1/lessons/{lessonId}/checkpoints/{checkpointId}/answer", requireAuth(http.HandlerFunc(tracksH.AnswerCheckpoint)))

	// Dashboard routes
	mux.Handle("GET /api/v1/dashboard", requireAuth(http.HandlerFunc(dashH.GetSummary)))

	// Settings routes
	mux.Handle("GET /api/v1/settings/provider-keys", requireAuth(http.HandlerFunc(settingsH.ListProviderKeys)))
	mux.Handle("POST /api/v1/settings/provider-keys", requireAuth(http.HandlerFunc(settingsH.SaveProviderKey)))
	mux.Handle("POST /api/v1/settings/provider-keys/test", requireAuth(http.HandlerFunc(settingsH.TestProviderKey)))

	// Lab routes
	mux.Handle("GET /api/v1/labs", requireAuth(http.HandlerFunc(labH.ListEnvironments)))
	mux.Handle("POST /api/v1/labs/{id}/start", requireAuth(http.HandlerFunc(labH.StartSession)))
	mux.Handle("GET /api/v1/lab-sessions/{id}", requireAuth(http.HandlerFunc(labH.GetSession)))
	mux.Handle("POST /api/v1/lab-sessions/{id}/commands", requireAuth(http.HandlerFunc(labH.RecordCommand)))
	mux.Handle("POST /api/v1/lab-sessions/{id}/hints", requireAuth(http.HandlerFunc(labH.RevealHint)))
	mux.Handle("POST /api/v1/lab-sessions/{id}/written", requireAuth(http.HandlerFunc(labH.SubmitWritten)))
	mux.Handle("POST /api/v1/lab-sessions/{id}/end", requireAuth(http.HandlerFunc(labH.EndSession)))

	// Review queue routes
	mux.Handle("GET /api/v1/reviews/due", requireAuth(http.HandlerFunc(reviewH.ListDue)))
	mux.Handle("POST /api/v1/reviews/{id}/resolve", requireAuth(http.HandlerFunc(reviewH.Resolve)))
	mux.Handle("POST /api/v1/reviews/{id}/snooze", requireAuth(http.HandlerFunc(reviewH.Snooze)))

	// Global middleware: RequestID → Recover → Logging → CORS
	var h http.Handler = mux
	h = middleware.CORS(corsOrigin)(h)
	h = middleware.Logging(h)
	h = middleware.Recover(h)
	h = middleware.RequestID(h)

	return h
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{
		"service": "crucible",
		"status":  "ok",
	})
}
