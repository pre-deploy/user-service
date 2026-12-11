-- Create "users" table
CREATE TABLE "users" (
  "id" bigserial NOT NULL,
  "username" text NOT NULL,
  "email" text NULL,
  "phone" text NULL,
  "deleted" text NULL,
  "undeleted" text NULL,
  "reundeleted" text NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY ("id"),
  CONSTRAINT "users_username_key" UNIQUE ("username")
);
