-- +goose Up
CREATE SCHEMA reservena;
REVOKE ALL ON SCHEMA reservena FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA reservena REVOKE ALL ON TABLES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES IN SCHEMA reservena REVOKE ALL ON SEQUENCES FROM PUBLIC;
CREATE FUNCTION reservena.touch_updated_at() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS 'BEGIN NEW.updated_at := statement_timestamp(); RETURN NEW; END;';
REVOKE EXECUTE ON FUNCTION reservena.touch_updated_at() FROM PUBLIC;

-- +goose Down
DROP FUNCTION reservena.touch_updated_at();
DROP SCHEMA reservena;
