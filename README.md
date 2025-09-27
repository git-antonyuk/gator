# Gator 🐊

Gator is a powerful RSS feed aggregator CLI tool built in Go. It allows users to manage RSS feeds, follow their favorite content sources, and aggregate feed data with a clean command-line interface.

## Features

- 👤 **User Management**: Register, login, and manage multiple users
- 📰 **Feed Management**: Add, follow, and unfollow RSS feeds
- 🔄 **RSS Aggregation**: Fetch and parse RSS/XML feeds with proper HTML decoding
- 💾 **PostgreSQL Database**: Robust data storage with migrations
- 🛠️ **CLI Interface**: Easy-to-use command-line interface
- 📁 **Configuration**: JSON-based configuration management

## Quick Start

### Prerequisites

- Go 1.24.6 or later
- PostgreSQL 15+
- Make (optional, for development tasks)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/git-antonyuk/gator.git
cd gator
```

2. Install dependencies:
```bash
go mod download
```

3. Set up your database and configuration file (`~/.gatorconfig.json`):
```json
{
  "db_url": "postgres://username:password@localhost:5432/gator",
  "current_user_name": ""
}
```

4. Run database migrations:
```bash
make migration-up
```

## Usage

### User Commands

**Register a new user:**
```bash
go run . register <username>
```

**Login as existing user:**
```bash
go run . login <username>
```

**List all users:**
```bash
go run . users
```

**Reset all users (⚠️ destructive):**
```bash
go run . reset
```

### Feed Commands

**Add a new feed:**
```bash
go run . addfeed <feed_name> <feed_url>
```

**List all feeds:**
```bash
go run . feeds
```

**Follow an existing feed:**
```bash
go run . follow <feed_url>
```

**List feeds you're following:**
```bash
go run . following
```

**Unfollow a feed:**
```bash
go run . unfollow <feed_url>
```

**Aggregate/test an RSS feed:**
```bash
go run . agg <feed_url>
```

### Database Access

**Connect to PostgreSQL:**
```bash
psql postgres
\c gator
```

## Project Structure

```
gator/
├── main.go                 # CLI entry point and command handlers
├── go.mod                  # Go module dependencies
├── Makefile               # Development tasks
├── sqlc.yaml              # SQL code generation config
├── internal/
│   ├── config/            # Configuration management
│   └── database/          # Generated database code (SQLC)
└── sql/
    ├── queries/           # SQL queries for SQLC
    └── schema/            # Database migrations (Goose)
```

## License

This project is open source. Please check the license file for details.