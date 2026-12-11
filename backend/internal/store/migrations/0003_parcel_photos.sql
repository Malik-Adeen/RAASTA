-- Parcel photos (pickup + delivery) live in the existing proofs table as
-- kind = 'photo' rows. Bytes are stored in Postgres on purpose: no blob
-- storage service, no extra Azure cost. The client downsizes to <= 1280 px.
ALTER TABLE proofs
    ADD COLUMN stage        text CHECK (stage IN ('pickup','delivery')),
    ADD COLUMN content_type text,
    ADD COLUMN data         bytea,
    ADD COLUMN taken_by     uuid REFERENCES riders(user_id),
    ADD COLUMN created_at   timestamptz NOT NULL DEFAULT now();

ALTER TABLE proofs
    ADD CONSTRAINT proofs_photo_has_data
    CHECK (kind <> 'photo' OR (stage IS NOT NULL AND data IS NOT NULL));

-- One photo per order and stage; a re-upload replaces it (UPSERT).
CREATE UNIQUE INDEX proofs_order_stage_photo_uidx
    ON proofs (order_id, stage) WHERE kind = 'photo';
