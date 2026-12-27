-- +goose Up

-- A database owns a single directory, including its role assignments.
CREATE TABLE entra_directory (
    singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    tenant_id UUID NOT NULL CHECK (tenant_id <> '00000000-0000-0000-0000-000000000000')
);
