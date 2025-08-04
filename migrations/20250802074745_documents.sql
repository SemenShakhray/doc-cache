-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS documents (
    doc_id     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       VARCHAR(255) NOT NULL,
    mime       VARCHAR(255) NOT NULL,
    public     BOOLEAN NOT NULL DEFAULT true,
    file       BOOLEAN NOT NULL DEFAULT false,
    grant_list TEXT[] DEFAULT '{}',
    json_data  JSONB,
    created_at timestamp default now() NOT NULL
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS documents;
-- +goose StatementEnd
