CREATE TABLE users (
  id uuid default gen_random_uuid(),
  username text not null,
  email text not null unique,
  password text not null,
  created_at TIMESTAMP not null default now(),
  PRIMARY KEY(id)
);
