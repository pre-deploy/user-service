locals {
  db_user = urlescape(getenv("ATLAS_DB_USER"))
  db_pass = urlescape(getenv("ATLAS_DB_PASS"))
  db_addr = urlescape(getenv("ATLAS_DB_ADDR"))
  db_port = urlescape(getenv("ATLAS_DB_PORT"))
  db_name = urlescape(getenv("ATLAS_DB_NAME"))
}

env "local" {
  src = "file://internal/storage/postgres/schema.sql"

  migration {
    dir    = "file://migrations"
  }
  url = "postgres://${local.db_user}:${local.db_pass}@${local.db_addr}:${local.db_port}/${local.db_name}?sslmode=disable"
  dev = "docker://postgres/16/dev?search_path=public"
}

