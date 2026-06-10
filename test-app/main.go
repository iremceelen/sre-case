package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var errorCounter = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "test_app_errors_total",
		Help: "Total number of generated application errors",
	},
)

func main() {

	prometheus.MustRegister(errorCounter)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("test-app healthy"))
	})

	http.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {

		log.Println(`{"level":"error","message":"SPECIFIC_ERROR"}`)

		errorCounter.Inc()

		response := map[string]string{
			"status": "error generated",
		}

		json.NewEncoder(w).Encode(response)
	})

	http.Handle("/metrics", promhttp.Handler())

	log.Println("test-app started on :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
