package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
			"path":      r.URL.Path,
		})
	})

	fmt.Println("Hedef Backend Sunucusu :3000 portunda çalışıyor...")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
