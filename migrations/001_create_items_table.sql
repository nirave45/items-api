-- Migration: 001_create_items_table.sql
-- Run this once against your PostgreSQL database before starting the server.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS items (
    id          VARCHAR(36)      PRIMARY KEY,
    name        VARCHAR(255)     NOT NULL,
    description TEXT             NOT NULL DEFAULT '',
    quantity    INTEGER          NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    price       NUMERIC(10, 2)   NOT NULL DEFAULT 0.00 CHECK (price >= 0),
    created_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

-- Index for fast name lookups
CREATE INDEX IF NOT EXISTS idx_items_name ON items (name);

-- Index for chronological listing
CREATE INDEX IF NOT EXISTS idx_items_created_at ON items (created_at DESC);
