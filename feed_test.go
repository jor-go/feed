package feed_test

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/jor-go/feed"
)

func TestMarshalRSSFromSharedFeed(t *testing.T) {
	f := sampleFeed()

	out, err := f.MarshalRSS()
	if err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}
	if !strings.HasPrefix(string(out), xml.Header) {
		t.Fatalf("RSS output does not start with XML header: %q", out[:min(len(out), 32)])
	}

	var doc rssDoc
	if err := xml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal RSS: %v\n%s", err, out)
	}

	if doc.XMLName.Local != "rss" {
		t.Fatalf("root = %s, want rss", doc.XMLName.Local)
	}
	if doc.Version != "2.0" {
		t.Fatalf("version = %q, want 2.0", doc.Version)
	}
	if doc.Channel.Title != "Example & Feed" {
		t.Fatalf("channel title = %q", doc.Channel.Title)
	}
	if doc.Channel.LastBuildDate != "Wed, 13 May 2026 18:00:00 GMT" {
		t.Fatalf("lastBuildDate = %q", doc.Channel.LastBuildDate)
	}
	if doc.Channel.ManagingEditor != "jordan@example.com (Jordan)" {
		t.Fatalf("managingEditor = %q", doc.Channel.ManagingEditor)
	}
	if len(doc.Channel.Categories) != 1 || doc.Channel.Categories[0].Domain != "https://example.com/categories" || doc.Channel.Categories[0].Value != "Tech" {
		t.Fatalf("channel categories = %#v", doc.Channel.Categories)
	}
	if doc.Channel.Image == nil || doc.Channel.Image.URL != "https://example.com/logo.png" {
		t.Fatalf("channel image = %#v", doc.Channel.Image)
	}
	if len(doc.Channel.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(doc.Channel.Items))
	}

	item := doc.Channel.Items[0]
	if item.Title != "First <Post>" {
		t.Fatalf("item title = %q", item.Title)
	}
	if item.Description != "Description & details" {
		t.Fatalf("item description = %q", item.Description)
	}
	if item.Author != "alex@example.com (Alex)" {
		t.Fatalf("item author = %q", item.Author)
	}
	if item.GUID == nil || item.GUID.Value != "urn:post:1" || item.GUID.IsPermaLink != "false" {
		t.Fatalf("item guid = %#v", item.GUID)
	}
	if item.PubDate != "Tue, 12 May 2026 15:04:05 GMT" {
		t.Fatalf("item pubDate = %q", item.PubDate)
	}
	if len(item.Enclosures) != 1 || item.Enclosures[0].Length != "42" || item.Enclosures[0].Type != "audio/mpeg" {
		t.Fatalf("item enclosures = %#v", item.Enclosures)
	}
}

func TestMarshalAtomFromSharedFeed(t *testing.T) {
	f := sampleFeed()

	out, err := f.MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}

	var doc atomDoc
	if err := xml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal Atom: %v\n%s", err, out)
	}

	if doc.XMLName.Space != "http://www.w3.org/2005/Atom" || doc.XMLName.Local != "feed" {
		t.Fatalf("root = {%s}%s, want Atom feed", doc.XMLName.Space, doc.XMLName.Local)
	}
	if doc.Title != "Example & Feed" {
		t.Fatalf("title = %q", doc.Title)
	}
	if doc.ID != "urn:feed:example" {
		t.Fatalf("id = %q", doc.ID)
	}
	if doc.Updated != "2026-05-13T18:00:00Z" {
		t.Fatalf("updated = %q", doc.Updated)
	}
	if !strings.Contains(string(out), `xml:lang="en-us"`) {
		t.Fatalf("Atom output missing xml:lang:\n%s", out)
	}
	if len(doc.Links) != 2 || doc.Links[0].Rel != "alternate" || doc.Links[1].Rel != "self" {
		t.Fatalf("feed links = %#v", doc.Links)
	}
	if len(doc.Authors) != 1 || doc.Authors[0].Name != "Jordan" || doc.Authors[0].Email != "jordan@example.com" {
		t.Fatalf("authors = %#v", doc.Authors)
	}
	if len(doc.Categories) != 1 || doc.Categories[0].Term != "Tech" || doc.Categories[0].Scheme != "https://example.com/categories" {
		t.Fatalf("categories = %#v", doc.Categories)
	}
	if doc.Generator == nil || doc.Generator.Value != "feed" || doc.Generator.Version != "v0.1.0" {
		t.Fatalf("generator = %#v", doc.Generator)
	}
	if doc.Logo != "https://example.com/logo.png" {
		t.Fatalf("logo = %q", doc.Logo)
	}
	if len(doc.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(doc.Entries))
	}

	entry := doc.Entries[0]
	if entry.Title != "First <Post>" {
		t.Fatalf("entry title = %q", entry.Title)
	}
	if entry.ID != "urn:post:1" {
		t.Fatalf("entry id = %q", entry.ID)
	}
	if entry.Updated != "2026-05-13T17:30:00Z" || entry.Published != "2026-05-12T15:04:05Z" {
		t.Fatalf("entry dates = updated %q published %q", entry.Updated, entry.Published)
	}
	if entry.Summary == nil || entry.Summary.Value != "Summary & intro" {
		t.Fatalf("entry summary = %#v", entry.Summary)
	}
	if entry.Content == nil || entry.Content.Type != feed.ContentTypeHTML || entry.Content.Value != "<p>Hello & welcome</p>" {
		t.Fatalf("entry content = %#v", entry.Content)
	}
	if len(entry.Links) != 2 || entry.Links[1].Rel != "enclosure" || entry.Links[1].Length != "42" {
		t.Fatalf("entry links = %#v", entry.Links)
	}
}

func TestWriteMethods(t *testing.T) {
	f := sampleFeed()

	var rss bytes.Buffer
	if err := f.WriteRSS(&rss); err != nil {
		t.Fatalf("WriteRSS() error = %v", err)
	}
	if !strings.Contains(rss.String(), "<rss version=\"2.0\">") {
		t.Fatalf("WriteRSS output missing rss root:\n%s", rss.String())
	}

	var atom bytes.Buffer
	if err := f.WriteAtom(&atom); err != nil {
		t.Fatalf("WriteAtom() error = %v", err)
	}
	if !strings.Contains(atom.String(), `xmlns="http://www.w3.org/2005/Atom"`) {
		t.Fatalf("WriteAtom output missing Atom namespace:\n%s", atom.String())
	}
}

func TestValidateRSSReportsMissingRequiredFields(t *testing.T) {
	err := feed.Feed{}.ValidateRSS()
	if err == nil {
		t.Fatal("ValidateRSS() error = nil, want validation error")
	}
	msg := err.Error()
	for _, want := range []string{"feed title is required", "feed link is required", "feed description is required"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("ValidateRSS() = %q, missing %q", msg, want)
		}
	}
}

func TestValidateAtomReportsMissingUpdated(t *testing.T) {
	f := feed.New("Example", "https://example.com", "")
	f.ID = "urn:feed:example"
	f.Authors = []feed.Person{{Name: "Jordan"}}
	f.AddItem(feed.Item{
		Title:   "Item",
		Link:    "https://example.com/item",
		ID:      "urn:item:1",
		Updated: time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC),
	})

	err := f.ValidateAtom()
	if err == nil {
		t.Fatal("ValidateAtom() error = nil, want validation error")
	}
	if !strings.Contains(err.Error(), "feed updated time is required") {
		t.Fatalf("ValidateAtom() = %q", err.Error())
	}
}

func TestValidateAtomRejectsUnsupportedContentType(t *testing.T) {
	f := sampleFeed()
	f.Items[0].Content.Type = "application/json"

	err := f.ValidateAtom()
	if err == nil {
		t.Fatal("ValidateAtom() error = nil, want validation error")
	}
	if !strings.Contains(err.Error(), `content type must be "text", "html", or "xhtml"`) {
		t.Fatalf("ValidateAtom() = %q", err.Error())
	}
}

func TestMarshalRSSIgnoresAtomOnlyContentType(t *testing.T) {
	f := sampleFeed()
	f.Items[0].Content.Type = "application/json"

	if _, err := f.MarshalRSS(); err != nil {
		t.Fatalf("MarshalRSS() error = %v", err)
	}
}

func TestXMLEscaping(t *testing.T) {
	f := sampleFeed()

	out, err := f.MarshalAtom()
	if err != nil {
		t.Fatalf("MarshalAtom() error = %v", err)
	}
	xmlText := string(out)
	for _, want := range []string{
		"<title>Example &amp; Feed</title>",
		"<title>First &lt;Post&gt;</title>",
		"&lt;p&gt;Hello &amp; welcome&lt;/p&gt;",
	} {
		if !strings.Contains(xmlText, want) {
			t.Fatalf("Atom output missing %q:\n%s", want, xmlText)
		}
	}
}

func sampleFeed() *feed.Feed {
	f := feed.New("Example & Feed", "https://example.com", "Latest posts")
	f.ID = "urn:feed:example"
	f.Updated = time.Date(2026, 5, 13, 18, 0, 0, 0, time.UTC)
	f.Published = time.Date(2026, 5, 13, 17, 0, 0, 0, time.UTC)
	f.Language = "en-us"
	f.Copyright = "Copyright 2026 Example"
	f.Generator = "feed"
	f.GeneratorURI = "https://github.com/jor-go/feed"
	f.GeneratorVersion = "v0.1.0"
	f.Self = "https://example.com/feed.atom"
	f.TTL = 60
	f.Authors = []feed.Person{{
		Name:  "Jordan",
		Email: "jordan@example.com",
		URI:   "https://example.com/about",
	}}
	f.Categories = []feed.Category{{
		Term:   "Tech",
		Domain: "https://example.com/categories",
		Label:  "Technology",
	}}
	f.Image = &feed.Image{
		URL:    "https://example.com/logo.png",
		Title:  "Example & Feed",
		Link:   "https://example.com",
		Width:  88,
		Height: 31,
	}
	f.AddItem(feed.Item{
		Title:       "First <Post>",
		Link:        "https://example.com/posts/first",
		Description: "Description & details",
		Summary:     "Summary & intro",
		ID:          "urn:post:1",
		Published:   time.Date(2026, 5, 12, 15, 4, 5, 0, time.UTC),
		Updated:     time.Date(2026, 5, 13, 17, 30, 0, 0, time.UTC),
		Authors: []feed.Person{{
			Name:  "Alex",
			Email: "alex@example.com",
		}},
		Categories: []feed.Category{{
			Term:   "Go",
			Domain: "https://example.com/categories",
			Label:  "Go",
		}},
		Comments: "https://example.com/posts/first#comments",
		Content: feed.Content{
			Type:  feed.ContentTypeHTML,
			Value: "<p>Hello & welcome</p>",
		},
		Enclosures: []feed.Enclosure{{
			URL:    "https://example.com/audio.mp3",
			Length: 42,
			Type:   "audio/mpeg",
		}},
	})
	return f
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type rssDoc struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title          string        `xml:"title"`
	Link           string        `xml:"link"`
	Description    string        `xml:"description"`
	ManagingEditor string        `xml:"managingEditor"`
	LastBuildDate  string        `xml:"lastBuildDate"`
	Categories     []rssCategory `xml:"category"`
	Image          *rssImage     `xml:"image"`
	Items          []rssItem     `xml:"item"`
}

type rssImage struct {
	URL string `xml:"url"`
}

type rssItem struct {
	Title       string         `xml:"title"`
	Link        string         `xml:"link"`
	Description string         `xml:"description"`
	Author      string         `xml:"author"`
	Categories  []rssCategory  `xml:"category"`
	Comments    string         `xml:"comments"`
	Enclosures  []rssEnclosure `xml:"enclosure"`
	GUID        *rssGUID       `xml:"guid"`
	PubDate     string         `xml:"pubDate"`
}

type rssCategory struct {
	Domain string `xml:"domain,attr"`
	Value  string `xml:",chardata"`
}

type rssEnclosure struct {
	URL    string `xml:"url,attr"`
	Length string `xml:"length,attr"`
	Type   string `xml:"type,attr"`
}

type rssGUID struct {
	IsPermaLink string `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

type atomDoc struct {
	XMLName    xml.Name       `xml:"feed"`
	Title      string         `xml:"title"`
	ID         string         `xml:"id"`
	Updated    string         `xml:"updated"`
	Links      []atomLink     `xml:"link"`
	Authors    []atomPerson   `xml:"author"`
	Categories []atomCategory `xml:"category"`
	Generator  *atomGenerator `xml:"generator"`
	Logo       string         `xml:"logo"`
	Entries    []atomEntry    `xml:"entry"`
}

type atomEntry struct {
	Title      string         `xml:"title"`
	ID         string         `xml:"id"`
	Updated    string         `xml:"updated"`
	Published  string         `xml:"published"`
	Links      []atomLink     `xml:"link"`
	Authors    []atomPerson   `xml:"author"`
	Categories []atomCategory `xml:"category"`
	Summary    *atomText      `xml:"summary"`
	Content    *atomContent   `xml:"content"`
}

type atomText struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}

type atomContent struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}

type atomLink struct {
	Rel    string `xml:"rel,attr"`
	Type   string `xml:"type,attr"`
	Href   string `xml:"href,attr"`
	Length string `xml:"length,attr"`
}

type atomPerson struct {
	Name  string `xml:"name"`
	URI   string `xml:"uri"`
	Email string `xml:"email"`
}

type atomCategory struct {
	Term   string `xml:"term,attr"`
	Scheme string `xml:"scheme,attr"`
	Label  string `xml:"label,attr"`
}

type atomGenerator struct {
	URI     string `xml:"uri,attr"`
	Version string `xml:"version,attr"`
	Value   string `xml:",chardata"`
}
