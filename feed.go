package feed

import (
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	// ContentTypeText renders Atom content as plain text.
	ContentTypeText = "text"
	// ContentTypeHTML renders Atom content as escaped HTML markup.
	ContentTypeHTML = "html"
	// ContentTypeXHTML renders Atom content as raw XHTML markup.
	ContentTypeXHTML = "xhtml"
)

// Format identifies a parsed feed format.
type Format string

const (
	// FormatRSS identifies an RSS 2.0 feed.
	FormatRSS Format = "rss"
	// FormatAtom identifies an Atom 1.0 feed.
	FormatAtom Format = "atom"
)

// Feed contains the shared metadata and items that can be rendered as RSS 2.0
// or Atom 1.0.
type Feed struct {
	Title       string
	Link        string
	Description string
	ID          string

	// Updated is required for Atom and is rendered as RSS lastBuildDate.
	Updated time.Time
	// Published is rendered as RSS pubDate when set.
	Published time.Time

	Language         string
	Copyright        string
	Generator        string
	GeneratorURI     string
	GeneratorVersion string
	Self             string
	TTL              int

	Authors    []Person
	Categories []Category
	Image      *Image
	Items      []Item
}

// Item contains shared entry metadata that can be rendered as an RSS item or
// Atom entry.
type Item struct {
	Title       string
	Link        string
	Description string
	Summary     string
	ID          string

	Updated   time.Time
	Published time.Time

	Authors    []Person
	Categories []Category
	Comments   string
	Content    Content
	Enclosures []Enclosure
}

// Person describes a feed or item author.
type Person struct {
	Name  string
	Email string
	URI   string
}

// Category describes a category or tag. Domain maps to RSS domain and Atom
// scheme; Label is Atom-only.
type Category struct {
	Term   string
	Domain string
	Label  string
}

// Enclosure describes a media attachment. URL, Length, and Type are required
// by RSS 2.0 and map to Atom enclosure links.
type Enclosure struct {
	URL    string
	Length int64
	Type   string
}

// Image describes the optional RSS channel image.
type Image struct {
	URL         string
	Title       string
	Link        string
	Description string
	Width       int
	Height      int
}

// Content describes Atom entry content. Type defaults to "text"; "html" and
// "xhtml" are also supported.
type Content struct {
	Type  string
	Value string
}

// New creates a feed with the RSS-required channel fields.
func New(title, link, description string) *Feed {
	return &Feed{
		Title:       title,
		Link:        link,
		Description: description,
	}
}

// AddItem appends an item to the feed.
func (f *Feed) AddItem(item Item) {
	f.Items = append(f.Items, item)
}

// WriteRSS writes the RSS 2.0 XML document to w.
func (f Feed) WriteRSS(w io.Writer) error {
	out, err := f.MarshalRSS()
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

// WriteAtom writes the Atom 1.0 XML document to w.
func (f Feed) WriteAtom(w io.Writer) error {
	out, err := f.MarshalAtom()
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

// ValidationError describes one or more validation problems for a feed format.
type ValidationError struct {
	Format   string
	Problems []string
}

func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("feed: %s validation failed: %s", e.Format, strings.Join(e.Problems, "; "))
}

func validationError(format string, problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	return &ValidationError{Format: format, Problems: problems}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func atomID(primary, fallback string) string {
	return firstNonEmpty(primary, fallback)
}

func atomTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func rssTime(t time.Time) string {
	return t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
}

func itemUpdated(item Item) time.Time {
	if !item.Updated.IsZero() {
		return item.Updated
	}
	return item.Published
}

func itemSummary(item Item) string {
	return firstNonEmpty(item.Summary, item.Description)
}

func itemDescription(item Item) string {
	return firstNonEmpty(item.Description, item.Summary, item.Content.Value)
}

func contentType(content Content) string {
	switch strings.ToLower(strings.TrimSpace(content.Type)) {
	case "", ContentTypeText:
		return ContentTypeText
	case ContentTypeHTML:
		return ContentTypeHTML
	case ContentTypeXHTML:
		return ContentTypeXHTML
	default:
		return strings.TrimSpace(content.Type)
	}
}

func validateContent(format string, itemIndex int, content Content, problems *[]string) {
	if strings.TrimSpace(content.Value) == "" {
		return
	}
	switch contentType(content) {
	case ContentTypeText, ContentTypeHTML, ContentTypeXHTML:
	default:
		*problems = append(*problems, fmt.Sprintf("item %d content type must be %q, %q, or %q for %s", itemIndex, ContentTypeText, ContentTypeHTML, ContentTypeXHTML, format))
	}
}

func validateEnclosures(itemIndex int, enclosures []Enclosure, problems *[]string) {
	for i, enclosure := range enclosures {
		switch {
		case strings.TrimSpace(enclosure.URL) == "":
			*problems = append(*problems, fmt.Sprintf("item %d enclosure %d url is required", itemIndex, i))
		case strings.TrimSpace(enclosure.Type) == "":
			*problems = append(*problems, fmt.Sprintf("item %d enclosure %d type is required", itemIndex, i))
		case enclosure.Length < 0:
			*problems = append(*problems, fmt.Sprintf("item %d enclosure %d length must be non-negative", itemIndex, i))
		}
	}
}

func validateCategories(scope string, categories []Category, problems *[]string) {
	for i, category := range categories {
		if strings.TrimSpace(category.Term) == "" {
			*problems = append(*problems, fmt.Sprintf("%s category %d term is required", scope, i))
		}
	}
}

func usablePerson(person Person) bool {
	return strings.TrimSpace(person.Name) != "" || strings.TrimSpace(person.Email) != ""
}

func hasUsablePerson(people []Person) bool {
	for _, person := range people {
		if usablePerson(person) {
			return true
		}
	}
	return false
}
