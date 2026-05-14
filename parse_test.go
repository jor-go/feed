package feed_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jor-go/feed"
)

func TestParseRSSFromGeneratedFeed(t *testing.T) {
	original := sampleFeed()
	out, err := original.MarshalRSS()
	if err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}

	parsed, err := feed.ParseRSS(out)
	if err != nil {
		t.Fatalf("ParseRSS() error = %v", err)
	}

	if parsed.Title != original.Title || parsed.Link != original.Link || parsed.Description != original.Description {
		t.Fatalf("parsed feed metadata = %#v", parsed)
	}
	if !parsed.Updated.Equal(original.Updated) || !parsed.Published.Equal(original.Published) {
		t.Fatalf("parsed feed dates = updated %s published %s", parsed.Updated, parsed.Published)
	}
	if parsed.Language != original.Language || parsed.Copyright != original.Copyright || parsed.Generator != original.Generator {
		t.Fatalf("parsed channel fields = %#v", parsed)
	}
	if len(parsed.Authors) != 1 || parsed.Authors[0].Name != "Jordan" || parsed.Authors[0].Email != "jordan@example.com" {
		t.Fatalf("parsed authors = %#v", parsed.Authors)
	}
	if len(parsed.Categories) != 1 || parsed.Categories[0].Term != "Tech" || parsed.Categories[0].Domain != "https://example.com/categories" {
		t.Fatalf("parsed categories = %#v", parsed.Categories)
	}
	if parsed.Image == nil || parsed.Image.URL != original.Image.URL || parsed.Image.Width != original.Image.Width {
		t.Fatalf("parsed image = %#v", parsed.Image)
	}
	if len(parsed.Items) != 1 {
		t.Fatalf("parsed items = %d, want 1", len(parsed.Items))
	}

	item := parsed.Items[0]
	if item.Title != original.Items[0].Title || item.Link != original.Items[0].Link || item.Description != original.Items[0].Description {
		t.Fatalf("parsed item = %#v", item)
	}
	if item.ID != original.Items[0].ID {
		t.Fatalf("parsed item id = %q", item.ID)
	}
	if !item.Published.Equal(original.Items[0].Published) {
		t.Fatalf("parsed item published = %s", item.Published)
	}
	if len(item.Authors) != 1 || item.Authors[0].Name != "Alex" || item.Authors[0].Email != "alex@example.com" {
		t.Fatalf("parsed item authors = %#v", item.Authors)
	}
	if len(item.Enclosures) != 1 || item.Enclosures[0].Length != 42 || item.Enclosures[0].Type != "audio/mpeg" {
		t.Fatalf("parsed item enclosures = %#v", item.Enclosures)
	}
}

func TestParseAtomFromGeneratedFeed(t *testing.T) {
	original := sampleFeed()
	out, err := original.MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}

	parsed, err := feed.ParseAtom(out)
	if err != nil {
		t.Fatalf("ParseAtom() error = %v", err)
	}

	if parsed.Title != original.Title || parsed.Link != original.Link || parsed.Description != original.Description {
		t.Fatalf("parsed feed metadata = %#v", parsed)
	}
	if parsed.ID != original.ID || parsed.Self != original.Self || parsed.Language != original.Language {
		t.Fatalf("parsed feed ids/links = %#v", parsed)
	}
	if !parsed.Updated.Equal(original.Updated) {
		t.Fatalf("parsed updated = %s", parsed.Updated)
	}
	if parsed.Copyright != original.Copyright || parsed.Generator != original.Generator || parsed.GeneratorVersion != original.GeneratorVersion {
		t.Fatalf("parsed feed optional fields = %#v", parsed)
	}
	if parsed.Image == nil || parsed.Image.URL != original.Image.URL || parsed.Image.Title != original.Title || parsed.Image.Link != original.Link {
		t.Fatalf("parsed logo image = %#v", parsed.Image)
	}
	if len(parsed.Authors) != 1 || parsed.Authors[0].URI != "https://example.com/about" {
		t.Fatalf("parsed authors = %#v", parsed.Authors)
	}
	if len(parsed.Items) != 1 {
		t.Fatalf("parsed items = %d, want 1", len(parsed.Items))
	}

	item := parsed.Items[0]
	if item.Title != original.Items[0].Title || item.Link != original.Items[0].Link || item.ID != original.Items[0].ID {
		t.Fatalf("parsed item = %#v", item)
	}
	if !item.Updated.Equal(original.Items[0].Updated) || !item.Published.Equal(original.Items[0].Published) {
		t.Fatalf("parsed item dates = updated %s published %s", item.Updated, item.Published)
	}
	if item.Summary != original.Items[0].Summary {
		t.Fatalf("parsed summary = %q", item.Summary)
	}
	if item.Content.Type != feed.ContentTypeHTML || item.Content.Value != original.Items[0].Content.Value {
		t.Fatalf("parsed content = %#v", item.Content)
	}
	if len(item.Enclosures) != 1 || item.Enclosures[0].URL != original.Items[0].Enclosures[0].URL {
		t.Fatalf("parsed enclosures = %#v", item.Enclosures)
	}
}

func TestParseDetectsFormat(t *testing.T) {
	rss, err := sampleFeed().MarshalRSS()
	if err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}
	parsedRSS, format, err := feed.Parse(rss)
	if err != nil {
		t.Fatalf("Parse(RSS) error = %v", err)
	}
	if format != feed.FormatRSS || parsedRSS.Title == "" {
		t.Fatalf("Parse(RSS) = format %q feed %#v", format, parsedRSS)
	}

	atom, err := sampleFeed().MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}
	parsedAtom, format, err := feed.Read(strings.NewReader(string(atom)))
	if err != nil {
		t.Fatalf("Read(Atom) error = %v", err)
	}
	if format != feed.FormatAtom || parsedAtom.Title == "" {
		t.Fatalf("Read(Atom) = format %q feed %#v", format, parsedAtom)
	}
}

func TestParseConversions(t *testing.T) {
	rss, err := sampleFeed().MarshalRSS()
	if err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}
	parsedRSS, err := feed.ParseRSS(rss)
	if err != nil {
		t.Fatalf("ParseRSS() error = %v", err)
	}
	if _, err := parsedRSS.MarshalAtom(); err != nil {
		t.Fatalf("parsed RSS MarshalAtom() error = %v", err)
	}

	atom, err := sampleFeed().MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}
	parsedAtom, err := feed.ParseAtom(atom)
	if err != nil {
		t.Fatalf("ParseAtom() error = %v", err)
	}
	if _, err := parsedAtom.MarshalRSS(); err != nil {
		t.Fatalf("parsed Atom MarshalRSS() error = %v", err)
	}
}

func TestReadExplicitFormats(t *testing.T) {
	rss, err := sampleFeed().MarshalRSS()
	if err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}
	parsedRSS, err := feed.ReadRSS(strings.NewReader(string(rss)))
	if err != nil {
		t.Fatalf("ReadRSS() error = %v", err)
	}
	if parsedRSS.Title != sampleFeed().Title {
		t.Fatalf("ReadRSS title = %q", parsedRSS.Title)
	}

	atom, err := sampleFeed().MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}
	parsedAtom, err := feed.ReadAtom(strings.NewReader(string(atom)))
	if err != nil {
		t.Fatalf("ReadAtom() error = %v", err)
	}
	if parsedAtom.ID != sampleFeed().ID {
		t.Fatalf("ReadAtom id = %q", parsedAtom.ID)
	}
}

func TestParseAtomXHTMLContent(t *testing.T) {
	xml := `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Example</title>
  <id>urn:feed</id>
  <updated>2026-05-13T18:00:00Z</updated>
  <author><name>Jordan</name></author>
  <entry>
    <title type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml">Hello <b>World</b></div></title>
    <id>urn:item</id>
    <updated>2026-05-13T18:00:00Z</updated>
    <content type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml">Hello <b>World</b></div></content>
  </entry>
</feed>`

	parsed, err := feed.ParseAtom([]byte(xml))
	if err != nil {
		t.Fatalf("ParseAtom() error = %v", err)
	}
	if got := parsed.Items[0].Title; got != "Hello World" {
		t.Fatalf("parsed XHTML title = %q", got)
	}
	if parsed.Items[0].Content.Type != feed.ContentTypeXHTML {
		t.Fatalf("content type = %q", parsed.Items[0].Content.Type)
	}
	if !strings.Contains(parsed.Items[0].Content.Value, "<b>World</b>") {
		t.Fatalf("content value = %q", parsed.Items[0].Content.Value)
	}

	out, err := parsed.MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}
	if strings.Contains(string(out), "&lt;b&gt;World&lt;/b&gt;") {
		t.Fatalf("XHTML content was escaped:\n%s", out)
	}
	if !strings.Contains(string(out), "<b>World</b>") {
		t.Fatalf("XHTML content missing raw markup:\n%s", out)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{
			name: "malformed XML",
			data: "<rss>",
			want: "EOF",
		},
		{
			name: "unsupported root",
			data: "<rdf></rdf>",
			want: "unsupported root",
		},
		{
			name: "invalid RSS date",
			data: `<rss version="2.0"><channel><title>x</title><link>https://example.com</link><description>x</description><pubDate>not a date</pubDate></channel></rss>`,
			want: "pubDate",
		},
		{
			name: "invalid Atom date",
			data: `<feed xmlns="http://www.w3.org/2005/Atom"><title>x</title><id>urn:x</id><updated>not a date</updated></feed>`,
			want: "updated",
		},
		{
			name: "invalid TTL",
			data: `<rss version="2.0"><channel><title>x</title><link>https://example.com</link><description>x</description><ttl>no</ttl></channel></rss>`,
			want: "ttl",
		},
		{
			name: "invalid RSS enclosure length",
			data: `<rss version="2.0"><channel><title>x</title><link>https://example.com</link><description>x</description><item><title>i</title><enclosure url="https://example.com/a.mp3" length="no" type="audio/mpeg"/></item></channel></rss>`,
			want: "enclosure",
		},
		{
			name: "invalid Atom enclosure length",
			data: `<feed xmlns="http://www.w3.org/2005/Atom"><title>x</title><id>urn:x</id><updated>2026-05-13T18:00:00Z</updated><author><name>Jordan</name></author><entry><title>i</title><id>urn:i</id><updated>2026-05-13T18:00:00Z</updated><link rel="enclosure" href="https://example.com/a.mp3" length="no" type="audio/mpeg"/></entry></feed>`,
			want: "enclosure",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := feed.Parse([]byte(tt.data))
			if err == nil {
				t.Fatal("Parse() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Parse() error = %q, want substring %q", err.Error(), tt.want)
			}
		})
	}
}

func TestParseReturnsReaderError(t *testing.T) {
	_, _, err := feed.Read(errorReader{})
	if err == nil {
		t.Fatal("Read() error = nil, want reader error")
	}
	if !strings.Contains(err.Error(), "reader failed") {
		t.Fatalf("Read() error = %q", err.Error())
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) {
	return 0, errors.New("reader failed")
}

func TestParseRSSDateLayouts(t *testing.T) {
	rss := `<rss version="2.0"><channel>
  <title>Example</title>
  <link>https://example.com</link>
  <description>Latest</description>
  <lastBuildDate>13 May 2026 18:00:00 GMT</lastBuildDate>
  <item>
    <title>Hello</title>
    <pubDate>13 May 26 18:00 GMT</pubDate>
  </item>
</channel></rss>`

	parsed, err := feed.ParseRSS([]byte(rss))
	if err != nil {
		t.Fatalf("ParseRSS() error = %v", err)
	}
	wantFeed := time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC)
	if !parsed.Updated.Equal(wantFeed) {
		t.Fatalf("updated = %s, want %s", parsed.Updated, wantFeed)
	}
	wantItem := time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC)
	if !parsed.Items[0].Published.Equal(wantItem) {
		t.Fatalf("published = %s, want %s", parsed.Items[0].Published, wantItem)
	}
}
