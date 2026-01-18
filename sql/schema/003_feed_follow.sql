-- +goose Up
create table feed_follow (
    id uuid primary key not null,
    created_at timestamp not null,
    updated_at timestamp not null,
    user_id uuid not null,
      foreign key (user_id)
      references users (id)
      on delete cascade,
    feed_id uuid not null,
      foreign key (feed_id)
      references feeds (id)
      on delete cascade,
    unique (feed_id, user_id)
);

-- +goose Down
drop table feed_follow;
