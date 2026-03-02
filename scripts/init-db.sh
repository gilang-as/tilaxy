#!/bin/bash
set -e

# This script is executed when the PostgreSQL container starts for the first time
echo "Initializing database: $POSTGRES_DB"

# Create database if it doesn't exist
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    -- Create extensions if needed
    CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
    
    -- Grant permissions
    GRANT ALL PRIVILEGES ON DATABASE $POSTGRES_DB TO $POSTGRES_USER;
    
    -- You can add initial schema or seed data here
    -- Example:
    -- CREATE TABLE IF NOT EXISTS workspaces (
    --     id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    --     name VARCHAR(255) NOT NULL,
    --     created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    --     updated_at TIMESTAMP NOT NULL DEFAULT NOW()
    -- );
EOSQL

echo "Database initialization completed successfully"
