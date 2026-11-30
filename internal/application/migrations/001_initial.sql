CREATE TABLE users (
    user_id text PRIMARY KEY CHECK (length(user_id) BETWEEN 1 AND 256),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE identities (
    provider text NOT NULL,
    subject text NOT NULL,
    user_id text NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    PRIMARY KEY (provider, subject),
    CHECK (length(provider) BETWEEN 1 AND 128),
    CHECK (length(subject) BETWEEN 1 AND 512)
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id text NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz
);

CREATE INDEX sessions_user_idx ON sessions(user_id);
CREATE INDEX sessions_expiry_idx ON sessions(expires_at);

CREATE TABLE login_attempts (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    browser_hash bytea NOT NULL CHECK (octet_length(browser_hash) = 32),
    nonce text NOT NULL,
    pkce_verifier text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE INDEX login_attempts_expiry_idx ON login_attempts(expires_at);

CREATE TABLE characters (
    character_id text PRIMARY KEY CHECK (length(character_id) BETWEEN 1 AND 256),
    owner_id text NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    revision bigint NOT NULL CHECK (revision >= 1),
    document jsonb NOT NULL,
    schema_version integer GENERATED ALWAYS AS ((document->>'schema')::integer) STORED NOT NULL,
    system_id text GENERATED ALWAYS AS (document#>>'{profile,systemId}') STORED NOT NULL,
    edition_id text GENERATED ALWAYS AS (document#>>'{profile,editionId}') STORED NOT NULL,
    rules_version text GENERATED ALWAYS AS (document#>>'{profile,rulesetVersion}') STORED NOT NULL,
    CHECK (jsonb_typeof(document) = 'object'),
    CHECK (document->>'id' IS NOT NULL AND document->>'id' = character_id),
    CHECK (schema_version = 4),
    CHECK (length(system_id) > 0 AND length(edition_id) > 0),
    CHECK (length(rules_version) > 0)
);

CREATE INDEX characters_owner_idx ON characters(owner_id);

CREATE TABLE operation_receipts (
    character_id text NOT NULL REFERENCES characters(character_id) ON DELETE CASCADE,
    operation_id text NOT NULL CHECK (length(operation_id) BETWEEN 1 AND 256),
    payload_hash bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    result_revision bigint NOT NULL CHECK (result_revision >= 1),
    response jsonb NOT NULL,
    PRIMARY KEY (character_id, operation_id),
    CHECK (jsonb_typeof(response) = 'object'),
    CHECK (response->>'id' IS NOT NULL AND response->>'id' = character_id)
);
