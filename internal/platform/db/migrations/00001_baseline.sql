-- +goose Up
-- Baseline: establishes the goose version table. Feature tables arrive in later migrations.
SELECT 1;

-- +goose Down
SELECT 1;
