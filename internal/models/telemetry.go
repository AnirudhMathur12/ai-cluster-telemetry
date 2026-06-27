package models

type OTLPPayload struct {
	ResourceLogs []struct {
		ScopeLogs []struct {
			LogRecords []struct {
				Body struct {
					StringValue string `json:"stringValue"`
				} `json:"body"`
			} `json:"logRecords"`
		} `json:"scopeLogs"`
	} `json:"resourceLogs"`
}

type TelemetryLog struct {
	Time          string `json:"time"`
	Level         string `json:"level"`
	Msg           string `json:"msg"`
	JobID         string `json:"job_id"`
	RequestedGPUs int    `json:"requested_gpus"`
	RuntimeTicks  int    `json:"runtime_ticks"`
	ErrorReason   string `json:"error_reason"`
}
