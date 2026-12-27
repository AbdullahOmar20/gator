# Gator

A CLI RSS feed aggregator written in Go.

- Add RSS feeds from across the internet to be collected
- Fetch several feeds concurrently using a worker pool
- Store the collected posts in a PostgreSQL database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post
- Filter posts by title, URL, feed or date, or fuzzy-search them by title
- Like posts and bookmark them, then list them later
- Read a post as a formatted, scrollable article in a terminal UI (TUI)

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

`agg` uses a **worker pool** to fetch feeds concurrently:

- 5 worker goroutines are started once and read feeds from a shared, buffered job channel.
- On start, and then on every tick, a feeder claims up to 10 of your followed feeds (never-fetched and least recently fetched first) and queues them. It waits whenever the queue is full.
- Each feed fetch has its own 30 second timeout, and an error in one feed does not stop the others.

Workers print how many new posts they saved per feed (`fetched 3 posts from feed Hacker News`) and report any feed errors. Already-saved posts are skipped by URL.

It runs until you stop it with `Ctrl+C`. On `Ctrl+C` or `SIGTERM` it stops claiming new feeds and lets the workers finish the fetches already in progress or queued before exiting. Run it in a separate terminal while you browse.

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

### Reading posts

This command requires a logged-in user. `<post_id>` is the ID printed above each post by `browse`, `search`, `liked-posts` and `bookmarks`.

| Command | Description |
| --- | --- |
| `gator view <post_id>` | Open a post in the terminal reader |

`view` downloads the post's web page, extracts the main article and renders it as styled Markdown in a full-screen TUI. The title and date stay fixed at the top (the publish date, or the date the post was saved if the feed gave none), and the text wraps to the width of your terminal, including after a resize.

The footer shows how far you have scrolled as a percentage, along with the main controls:

| Key | Action |
| --- | --- |
| `↑` / `k` / mouse wheel up | Scroll up |
| `↓` / `j` / mouse wheel down | Scroll down |
| `q` / `Ctrl+C` | Quit |

The page is fetched each time you open a post, so you need a network connection and there may be a short pause before the reader appears. If the page can't be fetched or read (the request times out after 30 seconds), the reader shows the post's description from the feed instead, or an error message if there is none.

### Likes and bookmarks

These commands require a logged-in user. `<post_id>` is the same ID used by `view`.

| Command | Description |
| --- | --- |
| `gator like <post_id>` | Like a post |
| `gator unlike <post_id>` | Remove your like from a post |
| `gator liked-posts` | List the posts you liked, most recently liked first |
| `gator bookmark <post_id>` | Bookmark a post |
| `gator remove-bookmark <post_id>` | Remove a post from your bookmarks |
| `gator bookmarks` | List your bookmarked posts, most recently bookmarked first |

Likes and bookmarks are kept separately for each user.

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

# read a post using the ID shown above it
gator view <post_id>

# like or bookmark it
gator like <post_id>
gator bookmark <post_id>
gator bookmarks
```

## Coming features

Crossed-out items are already implemented.

- sorting options to the `browse` command
- ~~Filtering options to the `browse` command~~
- ~~Pagination to the `browse` command~~
- ~~Concurrency to the `agg` command so that it can fetch more frequently~~
- ~~Search command that allows for fuzzy searching of posts~~
- ~~Bookmarking or liking posts~~
- ~~TUI that allows you to view a post in the terminal in a more readable format~~
- Post picker in the TUI to browse and select a post without copying its ID
- Like and bookmark posts from within the TUI
- Add an HTTP API (and authentication/authorization) that allows other users to interact with the service remotely
- Write a service manager that keeps the `agg` command running in the background and restarts it if it crashes
