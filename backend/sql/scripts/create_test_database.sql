-- https://stackoverflow.com/a/876565

SELECT pg_terminate_backend(pg_stat_activity.pid) FROM pg_stat_activity
WHERE pg_stat_activity.datname = 'sport' AND pid <> pg_backend_pid();

CREATE DATABASE sport_test WITH TEMPLATE sport OWNER postgres;
