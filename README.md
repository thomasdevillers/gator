# gator

gator is a command-line RSS feed aggregator written in Go. Follow feeds, collect posts in PostgreSQL, and browse the newest posts from feeds you follow.

## Requirements

- Go 1.27.1 or newer (see `go.mod`)
- PostgreSQL, installed and running
- [Goose](https://github.com/pressly/goose) for database migrations
- [sqlc](https://sqlc.dev/) only if you change SQL queries and need to regenerate Go code

## Setup

Run these commands from the project directory.

1. Create a database:

   ```sh
   createdb gator
   ```

2. Create `~/.gatorconfig.json`, replacing the connection details with your own:

   ```json
   {
     "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
     "current_user_name": ""
   }
   ```

   Use `sslmode=disable` only for local development.

3. Install Goose and apply the database migrations:

   ```sh
   go install github.com/pressly/goose/v3/cmd/goose@latest
   goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
   ```

4. Build the CLI:

   ```sh
   go build -o gator .
   ```

## Quick start

Register a user and add a feed. Adding a feed automatically follows it.

```sh
./gator register alice
./gator addfeed "Wagslane" "https://www.wagslane.dev/index.xml"
./gator agg 1m
```

`agg` runs continuously, fetching one feed per interval. Stop it with Ctrl+C. In another terminal, browse collected posts:

```sh
./gator browse
./gator browse 5
```

`browse` shows the newest posts from feeds followed by the current user. The optional limit defaults to **2** and must be a positive integer.

## Commands

| Command | Description |
| --- | --- |
| `register <username>` | Create a user and make them the current user. |
| `login <username>` | Switch to an existing user. |
| `users` | List users and identify the current user. |
| `addfeed <name> <url>` | Add and follow an RSS feed. |
| `feeds` | List all feeds. |
| `follow <url>` | Follow an existing feed. |
| `following` | List feeds followed by the current user. |
| `unfollow <url>` | Unfollow a feed. |
| `agg <interval>` | Collect posts continuously, using a positive Go duration such as `30s` or `1m`. |
| `browse [limit]` | Show the latest followed-feed posts; defaults to 2. |
| `reset` | **Destructive:** delete all users and any records removed by cascading database constraints. |

User-specific commands require a registered current user. The current username is stored in `~/.gatorconfig.json`.

## Development

After changing queries in `sql/queries`, regenerate the database code:

```sh
sqlc generate
```

Build and check the project:

```sh
go build ./...
go vet ./...
```
