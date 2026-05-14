package feed_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/jor-go/feed"
)

func ExampleFeed_MarshalRSS() {
	f := feed.New("Example Feed", "https://example.com", "Latest posts")
	f.AddItem(feed.Item{
		Title:       "Hello",
		Link:        "https://example.com/hello",
		Description: "A short post.",
		Published:   time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC),
	})

	out, err := f.MarshalRSS()
	fmt.Println(err == nil)
	fmt.Println(strings.Contains(string(out), `<rss version="2.0">`))
	// Output:
	// true
	// true
}

func ExampleFeed_MarshalAtom() {
	f := feed.New("Example Feed", "https://example.com", "Latest posts")
	f.ID = "urn:example:feed"
	f.Updated = time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC)
	f.Authors = []feed.Person{{Name: "Jordan"}}
	f.AddItem(feed.Item{
		Title:   "Hello",
		Link:    "https://example.com/hello",
		ID:      "urn:example:hello",
		Updated: time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC),
		Summary: "A short post.",
	})

	out, err := f.MarshalAtom()
	fmt.Println(err == nil)
	fmt.Println(strings.Contains(string(out), `xmlns="http://www.w3.org/2005/Atom"`))
	// Output:
	// true
	// true
}

func ExampleParse() {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Example Feed</title>
    <link>https://example.com</link>
    <description>Latest posts</description>
    <item>
      <title>Hello</title>
      <link>https://example.com/hello</link>
      <description>A short post.</description>
    </item>
  </channel>
</rss>`)

	f, format, err := feed.Parse(raw)
	fmt.Println(err == nil)
	fmt.Println(format)
	fmt.Println(f.Items[0].Title)
	// Output:
	// true
	// rss
	// Hello
}
