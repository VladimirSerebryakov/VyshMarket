\getenv orders_password ORDERS_DB_PASSWORD
\getenv payments_password PAYMENTS_DB_PASSWORD

CREATE ROLE orders_user LOGIN PASSWORD :'orders_password';
CREATE ROLE payments_user LOGIN PASSWORD :'payments_password';

CREATE DATABASE orders_db OWNER orders_user;
CREATE DATABASE payments_db OWNER payments_user;

REVOKE ALL ON DATABASE orders_db FROM PUBLIC;
REVOKE ALL ON DATABASE payments_db FROM PUBLIC;

\connect orders_db
SET ROLE orders_user;
\include /migrations/orders/001_create_orders_and_outbox.sql

\connect payments_db
SET ROLE payments_user;
\include /migrations/payments/001_create_accounts_inbox_and_outbox.sql
