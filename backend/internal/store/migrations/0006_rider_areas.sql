-- A rider covers several areas. riders.zone stays as the rider's home area
-- (base / starting point) and is always one of the rider's areas; the service
-- enforces that. ZoneStrategy matches an order's zone against these rows.
CREATE TABLE rider_areas (
    rider_id uuid NOT NULL REFERENCES riders(user_id) ON DELETE CASCADE,
    area     text NOT NULL,
    PRIMARY KEY (rider_id, area)
);

CREATE INDEX rider_areas_area_idx ON rider_areas (area);

INSERT INTO rider_areas (rider_id, area)
SELECT user_id, zone FROM riders WHERE zone IS NOT NULL AND zone <> '';
