-- Preserve all schema-4 documents and receipts. Only widen the permitted
-- document versions; the generated identity/profile columns are unchanged.
ALTER TABLE characters DROP CONSTRAINT characters_schema_version_check;
ALTER TABLE characters ADD CONSTRAINT characters_schema_version_check CHECK (schema_version IN (4, 5));
