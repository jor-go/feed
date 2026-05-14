# Feed

[![GoDoc Widget]][GoDoc]

Go library to output RSS 2.0 and Atom 1.0 feeds from one shared feed model.

## Install

```sh
go get github.com/jor-go/feed
```

## Usage

```go
package main

import (
	"log"
	"os"
	"time"

	"github.com/jor-go/feed"
)

func main() {
	f := feed.New("Example Feed", "https://example.com", "Latest posts")
	f.ID = "urn:example:feed"
	f.Updated = time.Now().UTC()
	f.Authors = []feed.Person{{Name: "Jordan"}}

	f.AddItem(feed.Item{
		Title:     "Hello",
		Link:      "https://example.com/hello",
		ID:        "urn:example:hello",
		Updated:   time.Now().UTC(),
		Summary:   "A short post.",
		Content:   feed.Content{Type: feed.ContentTypeHTML, Value: "<p>A short post.</p>"},
		Published: time.Now().UTC(),
	})

	if err := f.WriteRSS(os.Stdout); err != nil {
		log.Fatal(err)
	}

	if err := f.WriteAtom(os.Stdout); err != nil {
		log.Fatal(err)
	}
}
```

## API

- `feed.New(title, link, description string)` creates a shared feed.
- `(*Feed) AddItem(feed.Item)` appends an item once for both formats.
- `Feed.MarshalRSS` and `Feed.WriteRSS` render RSS 2.0.
- `Feed.MarshalAtom` and `Feed.WriteAtom` render Atom 1.0.
- `feed.Parse`, `feed.ParseRSS`, `feed.ParseAtom`, `feed.Read`, `feed.ReadRSS`, and `feed.ReadAtom` parse existing feeds into the shared model.
- `Feed.ValidateRSS` and `Feed.ValidateAtom` report format-specific missing fields before rendering.

RSS requires feed `Title`, `Link`, and `Description`. Atom requires feed `Title`, an ID source (`ID` or `Link`), `Updated`, and either feed-level authors or item-level authors.

## Parsing

```go
raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Example Feed</title>
    <link>https://example.com</link>
    <description>Latest posts</description>
  </channel>
</rss>`)

f, format, err := feed.Parse(raw)
if err != nil {
	log.Fatal(err)
}

log.Println(format, f.Title)
```

Parsing is intentionally practical: recognized RSS and Atom fields are mapped into `Feed`, unknown extension elements are ignored, and malformed XML, unsupported roots, invalid dates, invalid TTL values, and invalid enclosure lengths return errors.

## Specs

- Atom: [RFC 4287](https://www.rfc-editor.org/rfc/rfc4287) and `rfc/rfc4287.txt`
- RSS 2.0: [RSS 2.0 Specification](https://www.rssboard.org/rss-specification)

[GoDoc Widget]: https://pkg.go.dev/badge/github.com/jor-go/feed.svg
[GoDoc]: https://pkg.go.dev/github.com/jor-go/feed
