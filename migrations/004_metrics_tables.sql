-- Опциональные таблицы для будущих агрегатов метрик / отчётности.
-- Сейчас Prometheus scrapes /metrics; при необходимости раскомментируйте.

-- CREATE TABLE IF NOT EXISTS metric_snapshots (
--     id BIGSERIAL PRIMARY KEY,
--     captured_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
--     name TEXT NOT NULL,
--     labels JSONB,
--     value DOUBLE PRECISION NOT NULL
-- );
-- CREATE INDEX IF NOT EXISTS idx_metric_snapshots_captured ON metric_snapshots (captured_at DESC);

SELECT 1;
