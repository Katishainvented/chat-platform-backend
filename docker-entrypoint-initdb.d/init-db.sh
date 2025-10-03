#!/bin/sh
set -e

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE messenger_auth;
    CREATE DATABASE messenger_chat;
    CREATE DATABASE messenger_notification;
EOSQL
