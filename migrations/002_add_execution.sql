-- Migration: Add execution fields to jobs table
-- Version: 2
-- Date: 2024-01-01

BEGIN TRANSACTION;

-- Добавляем новые колонки для выполнения задач
ALTER TABLE jobs ADD COLUMN container_id TEXT;
ALTER TABLE jobs ADD COLUMN container_image TEXT;
ALTER TABLE jobs ADD COLUMN container_command TEXT; -- JSON array
ALTER TABLE jobs ADD COLUMN execution_time_ms INTEGER DEFAULT 0;
ALTER TABLE jobs ADD COLUMN cpu_usage_percent REAL DEFAULT 0.0;
ALTER TABLE jobs ADD COLUMN memory_usage_mb INTEGER DEFAULT 0;

-- Обновляем статусы для поддержки расширенного жизненного цикла
-- В SQLite мы не можем изменить CHECK constraint существующей таблицы,
-- поэтому нужно пересоздать таблицу или управлять статусами на уровне приложения

-- Создаем индекс для быстрого поиска по контейнеру
CREATE INDEX IF NOT EXISTS idx_jobs_container_id ON jobs(container_id);

-- Создаем индекс для поиска активных задач
CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);

-- Обновляем версию базы данных
UPDATE schema_version SET version = 2;

COMMIT;