# RSS Gator

Project built as part of the Go Bootcamp on [Boot.Dev](https://boot.dev).

## Requirements

- Go 1.25.3 or higher
- PostgreSQL 15.4 or higher

## Installation

```bash
go install github.com/aleksaelezovic/rss-gator@latest
```

This will install the latest version of the RSS Gator application.

## Usage

To create a new user account with the provided username:
```bash
gator register <your-username>
```
> You will be automatically logged in.

This will log you in to your existing account:
```bash
gator login <your-username>
```

To list all registered users:
```bash
gator users
```

To add (subscribe) a new feed to the system:
```bash
gator addfeed <rss-feed-url>
```
> This will automatically make the logged in user a follower of the feed.

To start a process which will aggregate all feeds every so often:
```bash
gator agg <duration>
```
> For duration use i.e 1s, 1h, 2d etc.

To list all added feeds in the system:
```bash
gator feeds
```

To list all the feeds that you are following:
```bash
gator following
```

To list all added feeds in the system:
```bash
gator feeds
```

To follow a new feed:
```bash
gator follow <rss-feed-url>
```

To unfollow a new feed:
```bash
gator unfollow <rss-feed-url>
```

To browse all the saved posts:
```bash
gator browse [limit=2]
```
> You can set the limit of posts to be displayed. Default value is 2.
