-- +goose Up
alter table feeds
add column created_at timestamp not null default now(),
add column updated_at timestamp not null default now();

-- +goose Down
drop table feeds;
