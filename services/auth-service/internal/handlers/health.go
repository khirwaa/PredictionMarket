package handlers

import (
	"encoding/json"
	"net/http"
)

// Health is called by the ALB every 30 seconds to confirm the container
// is alive. Must return 200 or ECS will restart the task.
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
