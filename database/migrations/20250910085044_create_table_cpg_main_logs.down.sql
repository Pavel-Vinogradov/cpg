DROP INDEX IF EXISTS idx_main_logs_borrower_uuid;
DROP INDEX IF EXISTS idx_main_logs_loan_application_uuid;
DROP INDEX IF EXISTS idx_main_logs_status;
DROP INDEX IF EXISTS idx_main_logs_details;

DROP TABLE IF EXISTS main_logs;
DROP TYPE IF EXISTS status_logs_enum;
DROP SEQUENCE IF EXISTS main_logs_id_seq;