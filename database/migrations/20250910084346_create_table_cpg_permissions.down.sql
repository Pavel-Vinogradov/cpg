DROP INDEX IF EXISTS idx_permissions_borrower_uuid;
DROP INDEX IF EXISTS idx_permissions_loan_application_uuid;
DROP INDEX IF EXISTS idx_permissions_provider_id;

DROP TABLE IF EXISTS "permissions";
DROP SEQUENCE IF EXISTS permissions_id_seq;