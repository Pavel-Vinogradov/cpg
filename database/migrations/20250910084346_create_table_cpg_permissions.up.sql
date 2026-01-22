CREATE TABLE IF NOT EXISTS "permissions"
(
    "id"                    SERIAL
        constraint permissions_pk
            PRIMARY KEY,
    "created_at"            TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"            TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "loan_application_uuid" varchar(50)              NOT NULL,
    "borrower_uuid"         varchar(50)              NOT NULL,
    "provider_id"           integer                  NOT NULL,
    "start_at"              TIMESTAMP WITH TIME ZONE NOT NULL,
    "end_at"                TIMESTAMP WITH TIME ZONE NOT NULL,
    "permission"            varchar(255)             NOT NULL,
    "purposes"              varchar(30)              NOT NULL,
    "is_active"             boolean                           DEFAULT true,
    CONSTRAINT fk_permissions_providers
        FOREIGN KEY(provider_id)
            REFERENCES providers(id)
);

create sequence if not exists permissions_id_seq
    as integer;

CREATE INDEX IF NOT EXISTS idx_permissions_borrower_uuid
    on "permissions" (borrower_uuid);

CREATE INDEX IF NOT EXISTS idx_permissions_loan_application_uuid
    on "permissions" (loan_application_uuid);

CREATE INDEX IF NOT EXISTS idx_permissions_provider_id
    on "permissions" (provider_id);

alter table permissions
    alter column id set default nextval('permissions_id_seq'::regclass);