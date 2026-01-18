-- +goose Up
create table posts (
  id uuid primary key not null,
  url text unique not null,
  feed_id uuid not null,
    foreign key (feed_id)
    references feeds (id)
    on delete cascade,
  title text not null,
  description text not null,
  published_at timestamp not null,
  created_at timestamp not null,
  updated_at timestamp
);

-- +goose Down
drop table posts;
