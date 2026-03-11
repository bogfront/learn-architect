package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type temperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

var (
	rng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu sync.Mutex
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/temperature", temperatureByLocation)
	mux.HandleFunc("/temperature/", temperatureBySensorID)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	addr := ":8081"
	log.Printf("temperature-api started on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func temperatureByLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	location := r.URL.Query().Get("location")
	sensorID := r.URL.Query().Get("sensorId")

	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}

	writeJSON(w, http.StatusOK, buildResponse(location, sensorID))
}

func temperatureBySensorID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	sensorID := strings.TrimPrefix(r.URL.Path, "/temperature/")
	if sensorID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "sensor ID is required"})
		return
	}

	location := locationBySensorID(sensorID)
	writeJSON(w, http.StatusOK, buildResponse(location, sensorID))
}

func locationBySensorID(sensorID string) string {
	switch sensorID {
	case "1":
		return "Living Room"
	case "2":
		return "Bedroom"
	case "3":
		return "Kitchen"
	default:
		return fmt.Sprintf("Room-%s", sensorID)
	}
}

func buildResponse(location, sensorID string) temperatureResponse {
	rngMu.Lock()
	v := randomTemperature(location)
	rngMu.Unlock()

	return temperatureResponse{
		Value:       v,
		Unit:        "C",
		Timestamp:   time.Now().UTC(),
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: "Simulated temperature sensor",
	}
}

func randomTemperature(location string) float64 {
	base := 20.0
	switch location {
	case "Living Room":
		base = 22.0
	case "Bedroom":
		base = 20.0
	case "Kitchen":
		base = 23.0
	}

	// Add random ±5C fluctuation and one decimal precision.
	value := base + (rng.Float64()*10 - 5)
	return roundTo1(value)
}

func roundTo1(v float64) float64 {
	s := fmt.Sprintf("%.1f", v)
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return v
	}
	return f
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("json encode error: %v", err)
	}
}
