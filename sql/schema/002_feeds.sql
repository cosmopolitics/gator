-- +goose Up
create table feeds (
    id uuid primary key,
    url text unique not null,
    name text not null,
    user_id uuid not null,
    foreign key (user_id)
    references users (id)
    on delete cascade
);

-- +goose Down
drop table feeds;
