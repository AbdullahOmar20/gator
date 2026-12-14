# Gator

A CLI RSS feed aggregator written in Go.

- Add RSS feeds from across the internet to be collected
- Store the collected posts in a PostgreSQL database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post

## Requirements

- [Go](https://go.dev/dl/) 1.27 or newer
- [PostgreSQL](https://www.postgresql.org/download/) 16 or newer
- [Goose](https://github.com/pressly/goose) to run the database migrations

## Installation

Install the `gator` binary:

```bash
go install github.com/AbdullahOmar20/gator@latest
```

Make sure `$(go env GOPATH)/bin` is in your `PATH` so the `gator` command is available.

## Setup

### 1. Create the database

```bash
psql -U postgres -c "CREATE DATABASE gator;"
```

### 2. Run the migrations

Clone the repo and apply the schema with Goose:

```bash
git clone https://github.com/AbdullahOmar20/gator.git
cd gator/sql/schema
goose postgres "postgres://username:password@localhost:5432/gator" up
```

### 3. Create the config file

Create a `.gatorconfig.json` file in your home directory (`~/.gatorconfig.json`):

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

`current_user_name` is set automatically when you `register` or `login`.

## Usage

```bash
gator <command> [args...]
```

### Users

| Command | Description |
| --- | --- |
| `gator register <name>` | Create a new user and log in as them |
| `gator login <name>` | Switch to an existing user |
| `gator users` | List all users (the current user is marked) |
| `gator reset` | Delete **all** users and their data (useful for development) |

### Feeds

These commands require a logged-in user.

| Command | Description |
| --- | --- |
| `gator addfeed <name> <url>` | Add a new feed and automatically follow it |
| `gator feeds` | List all feeds that have been added |
| `gator follow <url>` | Follow an existing feed by its URL |
| `gator unfollow <url>` | Unfollow a feed |
| `gator following` | List the feeds the current user follows |

### Aggregating and browsing

| Command | Description |
| --- | --- |
| `gator agg <time_between_reqs>` | Continuously fetch feeds and save new posts, e.g. `1m`, `30s`, `1h` |
| `gator browse [limit] [offset]` | Show the latest posts from feeds you follow (default limit: 2) |

`agg` runs until you stop it with `Ctrl+C`, so run it in a separate terminal while you browse.

## Example

```bash
gator register abdullah
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml

# in another terminal
gator agg 1m

# back in the first terminal
gator browse 10
```
