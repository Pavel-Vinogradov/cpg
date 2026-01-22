CREATE TYPE provider_type_enum AS ENUM (
    'tinkoff_id', -- Тиньков ID
    'gosuslugi', -- Госуслуги
    'mobile_id', -- Мобильный идентификатор
    'cpg', -- сервис ЦПГ ЕСИА
    'smev' -- Сервис СМЭВ через рисковый digital_identity
    );

CREATE TABLE IF NOT EXISTS providers
(
    "id"            SERIAL
        constraint providers_pk
            PRIMARY KEY,
    "created_at"    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "is_active"     boolean                           DEFAULT true, -- является ли провайдер на текущий момент активным
    "provider_code" provider_type_enum                DEFAULT 'cpg',
    "provider_name" TEXT                     NULL,                  -- описагние провайдера для большего пониания предназначения
    "priority"      INTEGER                           DEFAULT 1     -- это сортировка провайдера в случае изменения автоикремента
);

create sequence if not exists providers_id_seq
    as integer;

CREATE INDEX IF NOT EXISTS idx_providers_provider_code
    on "providers" USING hash (provider_code);

CREATE INDEX IF NOT EXISTS idx_providers_priority
    on "providers" (priority);

alter table providers
    alter column id set default nextval('providers_id_seq'::regclass);