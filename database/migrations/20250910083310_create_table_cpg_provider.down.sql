DROP INDEX IF EXISTS idx_providers_provider_code;
DROP INDEX IF EXISTS idx_providers_priority;

DROP TABLE IF EXISTS providers;
DROP TYPE IF EXISTS provider_type_enum;

DROP SEQUENCE IF EXISTS providers_id_seq;