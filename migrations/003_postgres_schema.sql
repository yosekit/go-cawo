-- PostgreSQL schema for CAWO
-- Run this to initialize the database

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Drop existing tables if they exist (for clean migration)
DROP TABLE IF EXISTS job_history CASCADE;
DROP TABLE IF EXISTS carbon_cache CASCADE;
DROP TABLE IF EXISTS jobs CASCADE;

-- Main jobs table
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('batch', 'realtime')),
    status TEXT NOT NULL CHECK (status IN ('pending', 'scheduled', 'running', 'completed', 'failed', 'cancelled')),
    
    -- Resource requirements
    cpu_cores INTEGER NOT NULL DEFAULT 1,
    ram_mb INTEGER NOT NULL DEFAULT 256,
    disk_mb INTEGER NOT NULL DEFAULT 1024,
    
    -- Container info
    container_image TEXT,
    command TEXT[],
    environment JSONB,
    volumes JSONB,
    
    -- Scheduling info
    scheduled_region TEXT NOT NULL,
    actual_region TEXT,
    carbon_intensity REAL NOT NULL,
    
    -- Carbon metrics
    estimated_co2_kg REAL NOT NULL DEFAULT 0,
    saved_co2_kg REAL NOT NULL DEFAULT 0,
    execution_time_ms INTEGER DEFAULT 0,
    
    -- Timing
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    scheduled_at TIMESTAMP WITH TIME ZONE,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Result
    exit_code INTEGER,
    error_message TEXT,
    logs TEXT,
    
    -- Metadata
    metadata JSONB DEFAULT '{}'::jsonb
);

-- Job history table (for audit trail)
CREATE TABLE job_history (
    id SERIAL PRIMARY KEY,
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    changed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB
);

CREATE INDEX idx_job_history_job_id ON job_history (job_id);
CREATE INDEX idx_job_history_changed_at ON job_history (changed_at);

-- Carbon intensity cache table
CREATE TABLE carbon_cache (
    region TEXT PRIMARY KEY,
    carbon_intensity REAL NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    source TEXT NOT NULL,
    expiry_at TIMESTAMP WITH TIME ZONE NOT NULL
);

CREATE INDEX idx_carbon_cache_expiry ON carbon_cache (expiry_at);

-- Performance indexes
CREATE INDEX idx_jobs_status_region ON jobs(status, scheduled_region);
CREATE INDEX idx_jobs_carbon ON jobs(carbon_intensity);
CREATE INDEX idx_jobs_created_scheduled ON jobs(created_at, scheduled_at);
CREATE INDEX idx_jobs_status_created ON jobs(status, created_at);
CREATE INDEX idx_jobs_completed_at ON jobs(completed_at) WHERE completed_at IS NOT NULL;

-- Create function to update job history automatically
CREATE OR REPLACE FUNCTION update_job_history()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO job_history (job_id, status, metadata)
    VALUES (NEW.id, NEW.status, 
            jsonb_build_object(
                'old_status', OLD.status,
                'timestamp', NOW(),
                'region', NEW.scheduled_region
            ));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for job status changes
CREATE TRIGGER job_status_change_trigger
AFTER UPDATE OF status ON jobs
FOR EACH ROW
WHEN (OLD.status IS DISTINCT FROM NEW.status)
EXECUTE PROCEDURE update_job_history();

-- Create function to clean up expired carbon cache entries
CREATE OR REPLACE FUNCTION cleanup_expired_carbon_cache()
RETURNS VOID AS $$
BEGIN
    DELETE FROM carbon_cache WHERE expiry_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- Create materialized view for dashboard stats
CREATE MATERIALIZED VIEW dashboard_stats AS
SELECT
    COUNT(*) as total_jobs,
    COUNT(*) FILTER (WHERE status = 'running') as active_jobs,
    COUNT(*) FILTER (WHERE status = 'completed') as completed_jobs,
    COUNT(*) FILTER (WHERE status = 'failed') as failed_jobs,
    COALESCE(SUM(saved_co2_kg), 0) as total_co2_saved_kg,
    COALESCE(AVG(carbon_intensity), 0) as avg_carbon_intensity,
    COALESCE(AVG(execution_time_ms), 0) as avg_execution_time_ms,
    NOW() as last_updated
FROM jobs;

-- Create index for materialized view refresh
CREATE UNIQUE INDEX idx_dashboard_stats_unique ON dashboard_stats (last_updated);

-- GRANT под выделенного пользователя выполняйте вручную при необходимости.

-- Create a function to refresh dashboard stats (call periodically)
CREATE OR REPLACE FUNCTION refresh_dashboard_stats()
RETURNS VOID AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY dashboard_stats;
END;
$$ LANGUAGE plpgsql;