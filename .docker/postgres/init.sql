DO $$
BEGIN
   IF NOT EXISTS (
       SELECT FROM pg_database WHERE datname = 'goweb_practice'
   ) THEN
       PERFORM dblink_exec('dbname=' || current_database(),
           'CREATE DATABASE goweb_practice');
   END IF;
END
$$ LANGUAGE plpgsql;