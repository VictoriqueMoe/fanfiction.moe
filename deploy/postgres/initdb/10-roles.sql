\getenv app_password FANFICTION_DB_PASSWORD
\getenv monitor_password FANFICTION_MONITOR_PASSWORD

CREATE ROLE fanfiction LOGIN PASSWORD :'app_password';
CREATE DATABASE fanfiction OWNER fanfiction;

CREATE ROLE fanfiction_monitor LOGIN PASSWORD :'monitor_password';
GRANT pg_monitor TO fanfiction_monitor;
