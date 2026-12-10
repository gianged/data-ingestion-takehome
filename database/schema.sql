BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE items (
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    version bigint NOT NULL,
    name text NOT NULL,
    desciption text NOT NULL DEFAULT '',
    quantity int NOT NULL,
    create_at timestampz NOT NULL DEFAULT now(),
    update_at timestampz NOT NULL DEFAULT now(),
    --
    CONSTRAINT pk_items PRIMARY KEY (id),
    CONSTRAINT chk_item_version CHECK (version > 0),
    CONSTRAINT chk_item_quality CHECK (quantity >= 0)
);

COMMIT;
