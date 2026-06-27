CREATE TABLE IF NOT EXISTS job_telemetry (
    id SERIAL PRIMARY KEY,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    level VARCHAR(10) NOT NULL,
    event_msg VARCHAR(50) NOT NULL,
    job_id UUID,
    requested_gpus INT,
    runtime_ticks INT,
    error_reason TEXT
);
