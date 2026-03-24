-- +goose Up
CREATE TABLE IF NOT EXISTS p2p_nodes (
    id BIGSERIAL PRIMARY KEY,
    user_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    public_key TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT p2p_nodes_user_device_unique UNIQUE (user_id, device_id),
    CONSTRAINT p2p_nodes_user_id_not_blank CHECK (btrim(user_id) <> ''),
    CONSTRAINT p2p_nodes_device_id_not_blank CHECK (btrim(device_id) <> ''),
    CONSTRAINT p2p_nodes_public_key_not_blank CHECK (btrim(public_key) <> '')
);

CREATE INDEX IF NOT EXISTS idx_p2p_nodes_user_id ON p2p_nodes (user_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION p2p_nodes_set_updated_at_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trg_p2p_nodes_set_updated_at ON p2p_nodes;
CREATE TRIGGER trg_p2p_nodes_set_updated_at
BEFORE UPDATE ON p2p_nodes
FOR EACH ROW
EXECUTE FUNCTION p2p_nodes_set_updated_at_timestamp();

-- +goose Down
DROP TRIGGER IF EXISTS trg_p2p_nodes_set_updated_at ON p2p_nodes;
DROP FUNCTION IF EXISTS p2p_nodes_set_updated_at_timestamp();
DROP INDEX IF EXISTS idx_p2p_nodes_user_id;
DROP TABLE IF EXISTS p2p_nodes;
