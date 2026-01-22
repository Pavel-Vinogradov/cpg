DROP INDEX IF EXISTS idx_event_logs_main_log_id;
DROP INDEX IF EXISTS idx_event_logs_event_name;
DROP INDEX IF EXISTS idx_event_logs_event_data;

DROP TABLE IF EXISTS event_logs;
DROP TYPE IF EXISTS event_name_enum;
DROP SEQUENCE IF EXISTS event_logs_id_seq;