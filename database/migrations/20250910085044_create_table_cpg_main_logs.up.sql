CREATE TYPE status_logs_enum AS ENUM (
    'in_progress', --  процесс сейчас активен
    'success', -- процесс успешно завершен
    'error', -- процесс завершен с ошибкой
    'client_cancel', -- процесс завершен по инициативе клиента
    'system_cancel' -- процесс завершен по таймауту
    );

CREATE TABLE IF NOT EXISTS main_logs
(
    "id"                    SERIAL
        constraint main_logs_pk
            PRIMARY KEY,
    "created_at"            TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"            TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "loan_application_uuid" varchar(50)              NOT NULL,
    "borrower_uuid"         varchar(50)              NOT NULL,
    "provider_id"           integer                  NOT NULL,
    "status"                status_logs_enum         default 'in_progress',
    "start_at"              TIMESTAMP WITH TIME ZONE NOT NULL,
    "end_at"                TIMESTAMP WITH TIME ZONE NOT NULL,
    "time_spent"            DECIMAL(10, 3)           NOT NULL,
    "details"               JSONB                    NULL,
    CONSTRAINT fk_main_logs_providers
        FOREIGN KEY(provider_id)
            REFERENCES providers(id)
);

create sequence if not exists main_logs_id_seq
    as integer;

CREATE INDEX IF NOT EXISTS idx_main_logs_borrower_uuid
    on "main_logs" (borrower_uuid);

CREATE INDEX IF NOT EXISTS idx_main_logs_loan_application_uuid
    on "main_logs" (loan_application_uuid);

CREATE INDEX IF NOT EXISTS idx_main_logs_status
    on "main_logs" USING hash (status);

CREATE INDEX IF NOT EXISTS idx_main_logs_details
    on "main_logs" USING GIN (details);

alter table main_logs
    alter column id set default nextval('main_logs_id_seq'::regclass);