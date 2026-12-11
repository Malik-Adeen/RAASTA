-- Rider verification photo, shown to the customer while the parcel is with the
-- rider. Bytes are stored in Postgres on purpose (same reasoning as parcel
-- photos in 0003): no blob storage service, no extra Azure cost. The client
-- downsizes to <= 800 px; the server caps the body at 2 MiB.
ALTER TABLE riders
    ADD COLUMN photo              bytea,
    ADD COLUMN photo_content_type text;
