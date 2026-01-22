CREATE TYPE event_name_enum AS ENUM (
    'client_cancel_process', -- процесс был закрыт по инициативе клиента
    'drop_provider_process', -- процесс отвалился на стороне провайдера
    'success_auth_process', -- успешная авторизация
    'success_token_process', -- токен успешно получен
    'full_data_process', -- данные полностью получены
    'enough_data_process' -- данных достаточно для заполнения паспорта
    );

CREATE TABLE IF NOT EXISTS event_logs
(
    "id"          SERIAL
        constraint event_logs_pk
            PRIMARY KEY,
    "created_at"  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "main_log_id" INTEGER                  NOT NULL,
    "event_name"  event_name_enum          NULL,
    "event_data"  JSONB                    NULL,
    CONSTRAINT fk_event_logs_main_logs
        FOREIGN KEY(main_log_id)
            REFERENCES main_logs(id)
);

create sequence if not exists event_logs_id_seq
    as integer;

CREATE INDEX IF NOT EXISTS idx_event_logs_main_log_id
    ON event_logs (main_log_id);

CREATE INDEX IF NOT EXISTS idx_event_logs_event_name
    ON event_logs USING hash (event_name);

CREATE INDEX IF NOT EXISTS idx_event_logs_event_data
    ON event_logs USING gin (event_data);

alter table event_logs
    alter column id set default nextval('event_logs_id_seq'::regclass);