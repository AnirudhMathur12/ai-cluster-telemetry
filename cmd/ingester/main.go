package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"simul/internal/db"
	"simul/internal/models"
)

func otelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed. This endpoint only accepts POST requests.", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/v1/logs" {
		http.NotFound(w, r)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// var tl TelemetryLog
	// var tl string
	var payload models.OTLPPayload

	json_err := json.Unmarshal(body, &payload)
	if json_err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	var tl_logs []models.TelemetryLog

	for _, resLog := range payload.ResourceLogs {
		for _, scopeLog := range resLog.ScopeLogs {
			for _, logRecord := range scopeLog.LogRecords {

				rawText := logRecord.Body.StringValue
				if rawText == "" {
					continue
				}

				var tl models.TelemetryLog
				json.Unmarshal([]byte(rawText), &tl)
				tl_logs = append(tl_logs, tl)

				// fmt.Println(tl)
			}
		}
	}

	w.WriteHeader(http.StatusOK)

	query := `
	INSERT INTO job_telemetry (timestamp, level, event_msg, job_id, requested_gpus, runtime_ticks, error_reason)
	VALUES ($1, $2, $3, NULLIF($4, '')::uuid, $5, $6, $7)
	`

	for _, tl := range tl_logs {
		_, err := db.DB.Exec(query,
			tl.Time,
			tl.Level,
			tl.Msg,
			tl.JobID,
			tl.RequestedGPUs,
			tl.RuntimeTicks,
			tl.ErrorReason,
		)

		if err != nil {
			log.Fatal("Failed to insert to postgres: ", err)
		} else {
			fmt.Printf("Ingested %s event for job %s\n", tl.Msg, tl.JobID)
		}
	}
}

func main() {
	db.InitDB()

	http.HandleFunc("/v1/logs", otelHandler)

	in_port := ":8080"

	err := http.ListenAndServe(in_port, nil)
	if err != nil {
		panic(err)
	}
}
