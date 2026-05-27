// Package router wires HTTP routes declared in routes.toml to their
// handler functions using only the standard library's net/http ServeMux.
package router

import (
	"encoding/json"
	"net/http"

	"omniChannelservice/tomlloader"
	"omniChannelservice/util"
)

// New creates a *http.ServeMux with all routes from the config registered.
// Unknown handler names fall back to a 501 Not Implemented response.
func New(routes []tomlloader.RouteEntry, log *util.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	for _, r := range routes {
		h := resolve(r.Handler, log)
		pattern := r.Method + " " + r.Path // Go 1.22+ method+pattern routing
		mux.HandleFunc(pattern, h)
		log.Info("route registered: %-6s %s → %s", r.Method, r.Path, r.Handler)
	}

	return mux
}

// resolve maps a handler name string to an actual http.HandlerFunc.
func resolve(name string, log *util.Logger) http.HandlerFunc {
	switch name {
	case "HealthHandler":
		return healthHandler(log)
	case "GetUsersHandler":
		return getUsersHandler(log)
	case "CreateUserHandler":
		return createUserHandler(log)
	default:
		log.Warn("no handler found for %q, using 501 stub", name)
		return func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "not implemented: "+name, http.StatusNotImplemented)
		}
	}
}

// ── handlers ─────────────────────────────────────────────────────────────────

func healthHandler(log *util.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("health check from %s", r.RemoteAddr)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func getUsersHandler(log *util.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("get users request")
		// TODO: query integration.DB and return real rows
		writeJSON(w, http.StatusOK, []map[string]any{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		})
	}
}

func createUserHandler(log *util.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Info("create user request")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// TODO: insert via integration.DB
		writeJSON(w, http.StatusCreated, map[string]string{"result": "created"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
