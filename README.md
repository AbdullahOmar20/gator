# Gator

A CLI RSS feed aggregator written in Go.

- Add RSS feeds from across the internet to be collected
- Store the collected posts in a PostgreSQL database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post
- Filter posts by title, URL, feed or date, or fuzzy-search them by title

## Requirements

- [Go](https://go.dev/dl/) 1.27 or newer
- [PostgreSQL](https://www.postgresql.org/download/) 16 or newer
- [Goose](https://github.com/pressly/goose) to run the database migrations
- The `pg_trgm` PostgreSQL extension (bundled with the standard `postgresql-contrib` package), enabled by the migrations. It powers fuzzy search, and creating it may need a superuser or a user with `CREATE` privilege on the database.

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

### Aggregating, browsing and searching

| Command | Description |
| --- | --- |
| `gator agg <time_between_reqs>` | Continuously fetch the feeds you follow and save new posts, e.g. `1m`, `30s`, `1h` |
| `gator browse [flags]` | Show the latest posts from feeds you follow, with optional filters |
| `gator search <query>` | Fuzzy-search the titles of posts from feeds you follow |

#### `agg`

Every tick, `agg` claims up to 10 of your followed feeds (never-fetched and least recently fetched first) and hands them to a pool of 5 concurrent workers. Each feed fetch has a 30 second timeout. Workers print how many new posts they saved per feed (`fetched 3 posts from feed Hacker News`) and report any feed errors. Already-saved posts are skipped by URL.

It runs until you stop it with `Ctrl+C`. On `Ctrl+C` or `SIGTERM` it stops claiming new feeds and lets in-flight fetches finish before exiting. Run it in a separate terminal while you browse.

#### `browse`

Flags can be combined. All text filters are case-insensitive "contains" matches.

| Flag | Description | Default |
| --- | --- | --- |
| `-limit <n>` | Maximum number of posts to show (must be > 0) | `2` |
| `-offset <n>` | Number of posts to skip (must be >= 0) | `0` |
| `-title <text>` | Title contains text | |
| `-url <text>` | URL contains text | |
| `-feed <text>` | Feed name contains text | |
| `-since <YYYY-MM-DD>` | Published on or after this date | |
| `-before <YYYY-MM-DD>` | Published before this date | |

```bash
gator browse -limit 10 -feed "hacker" -since 2025-01-01
```

#### `search`

Matches post titles by word similarity (using `pg_trgm`), so partial words and small typos still match. Best matches come first, then newest. Multiple words are joined into one query and quoting is optional. Only the top 3 results are shown.

```bash
gator search postgres indexes
```

## Example

```bash
gator register abdullah
gator addfeed "Hacker News" https://news.ycombinator.com/rss
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml

# in another terminal
gator agg 1m

# back in the first terminal
gator browse -limit 10

# fuzzy search by title
gator search "go concurency"
```
