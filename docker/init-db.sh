#!/bin/bash
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" <<-EOSQL
    CREATE DATABASE order_ft;
    CREATE DATABASE user_ft;
    CREATE DATABASE payment_ft;
    CREATE DATABASE bot_ft;
EOSQL
