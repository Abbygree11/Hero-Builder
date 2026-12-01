-- Independent media aggregate. No image bytes in character JSON or gameplay
-- receipts. Deleting a character removes its current media and media receipts.
CREATE TABLE character_media_state (
    character_id text PRIMARY KEY REFERENCES characters(character_id) ON DELETE CASCADE,
    revision bigint NOT NULL CHECK (revision >= 0)
);

CREATE TABLE character_media_assets (
    character_id text NOT NULL REFERENCES character_media_state(character_id) ON DELETE CASCADE,
    section text NOT NULL CHECK (section IN ('portrait','biography','appearance','notes')),
    slot_index integer NOT NULL CHECK (slot_index BETWEEN 0 AND 3),
    asset_id text NOT NULL CHECK (asset_id ~ '^[0-9a-f]{64}$'),
    mime text NOT NULL CHECK (mime IN ('image/png','image/jpeg')),
    width integer NOT NULL CHECK (width BETWEEN 1 AND 4096),
    height integer NOT NULL CHECK (height BETWEEN 1 AND 4096),
    body bytea NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 8388608),
    PRIMARY KEY (character_id, section, slot_index),
    UNIQUE (character_id, asset_id),
    CHECK (section <> 'portrait' OR slot_index = 0),
    CHECK (width::bigint * height <= 8388608)
);

CREATE TABLE character_media_receipts (
    character_id text NOT NULL REFERENCES character_media_state(character_id) ON DELETE CASCADE,
    operation_id text NOT NULL CHECK (length(operation_id) BETWEEN 1 AND 256),
    payload_hash bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    result_revision bigint NOT NULL CHECK (result_revision >= 1),
    PRIMARY KEY (character_id, operation_id)
);
