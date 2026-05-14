package feed

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Read reads and parses an RSS 2.0 or Atom 1.0 feed from r.
func Read(r io.Reader) (*Feed, Format, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, "", err
	}
	return Parse(data)
}

// ReadRSS reads and parses an RSS 2.0 feed from r.
func ReadRSS(r io.Reader) (*Feed, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseRSS(data)
}

// ReadAtom reads and parses an Atom 1.0 feed from r.
func ReadAtom(r io.Reader) (*Feed, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseAtom(data)
}

// Parse parses an RSS 2.0 or Atom 1.0 feed and returns the detected format.
func Parse(data []byte) (*Feed, Format, error) {
	format, err := detectFormat(data)
	if err != nil {
		return nil, "", err
	}
	switch format {
	case FormatRSS:
		f, err := ParseRSS(data)
		return f, FormatRSS, err
	case FormatAtom:
		f, err := ParseAtom(data)
		return f, FormatAtom, err
	default:
		return nil, "", fmt.Errorf("feed: unsupported feed format %q", format)
	}
}

// ParseRSS parses an RSS 2.0 feed into the shared Feed model.
func ParseRSS(data []byte) (*Feed, error) {
	var doc rssDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.XMLName.Local != "rss" {
		return nil, fmt.Errorf("feed: expected RSS root <rss>, got <%s>", doc.XMLName.Local)
	}
	return rssDocumentFeed(doc)
}

// ParseAtom parses an Atom 1.0 feed into the shared Feed model.
func ParseAtom(data []byte) (*Feed, error) {
	var doc atomFeed
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.XMLName.Local != "feed" {
		return nil, fmt.Errorf("feed: expected Atom root <feed>, got <%s>", doc.XMLName.Local)
	}
	if doc.XMLName.Space != "" && doc.XMLName.Space != atomNamespace {
		return nil, fmt.Errorf("feed: unsupported Atom namespace %q", doc.XMLName.Space)
	}
	if doc.Lang == "" {
		doc.Lang = rootXMLLang(data)
	}
	return atomDocumentFeed(doc)
}

func detectFormat(data []byte) (Format, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return "", fmt.Errorf("feed: empty XML document")
			}
			return "", err
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "rss":
			return FormatRSS, nil
		case "feed":
			if start.Name.Space == "" || start.Name.Space == atomNamespace {
				return FormatAtom, nil
			}
			return "", fmt.Errorf("feed: unsupported Atom namespace %q", start.Name.Space)
		default:
			return "", fmt.Errorf("feed: unsupported root <%s>", start.Name.Local)
		}
	}
}

func rootXMLLang(data []byte) string {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local == "lang" && (attr.Name.Space == "xml" || attr.Name.Space == "http://www.w3.org/XML/1998/namespace") {
				return strings.TrimSpace(attr.Value)
			}
		}
		return ""
	}
}

func rssDocumentFeed(doc rssDocument) (*Feed, error) {
	channel := doc.Channel
	f := &Feed{
		Title:       strings.TrimSpace(channel.Title),
		Link:        strings.TrimSpace(channel.Link),
		Description: strings.TrimSpace(channel.Description),
		Language:    strings.TrimSpace(channel.Language),
		Copyright:   strings.TrimSpace(channel.Copyright),
		Generator:   strings.TrimSpace(channel.Generator),
		Categories:  categoriesFromRSS(channel.Categories),
		Items:       make([]Item, 0, len(channel.Items)),
	}
	if strings.TrimSpace(channel.TTL) != "" {
		ttl, err := strconv.Atoi(strings.TrimSpace(channel.TTL))
		if err != nil {
			return nil, fmt.Errorf("feed: RSS channel ttl: %w", err)
		}
		f.TTL = ttl
	}
	if channel.ManagingEditor != "" {
		f.Authors = append(f.Authors, parseRSSPerson(channel.ManagingEditor))
	}
	if channel.Image != nil {
		f.Image = &Image{
			URL:         strings.TrimSpace(channel.Image.URL),
			Title:       strings.TrimSpace(channel.Image.Title),
			Link:        strings.TrimSpace(channel.Image.Link),
			Description: strings.TrimSpace(channel.Image.Description),
			Width:       channel.Image.Width,
			Height:      channel.Image.Height,
		}
	}
	if strings.TrimSpace(channel.PubDate) != "" {
		published, err := parseRSSDate(channel.PubDate)
		if err != nil {
			return nil, fmt.Errorf("feed: RSS channel pubDate: %w", err)
		}
		f.Published = published
	}
	if strings.TrimSpace(channel.LastBuildDate) != "" {
		updated, err := parseRSSDate(channel.LastBuildDate)
		if err != nil {
			return nil, fmt.Errorf("feed: RSS channel lastBuildDate: %w", err)
		}
		f.Updated = updated
	} else if !f.Published.IsZero() {
		f.Updated = f.Published
	}
	for i, rssItem := range channel.Items {
		item, err := itemFromRSS(rssItem)
		if err != nil {
			return nil, fmt.Errorf("feed: RSS item %d: %w", i, err)
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}

func itemFromRSS(in rssItem) (Item, error) {
	out := Item{
		Title:       strings.TrimSpace(in.Title),
		Link:        strings.TrimSpace(in.Link),
		Description: strings.TrimSpace(in.Description),
		Comments:    strings.TrimSpace(in.Comments),
		Categories:  categoriesFromRSS(in.Categories),
		Enclosures:  make([]Enclosure, 0, len(in.Enclosures)),
	}
	if in.Author != "" {
		out.Authors = append(out.Authors, parseRSSPerson(in.Author))
	}
	if in.GUID != nil {
		out.ID = strings.TrimSpace(in.GUID.Value)
	}
	if strings.TrimSpace(in.PubDate) != "" {
		published, err := parseRSSDate(in.PubDate)
		if err != nil {
			return Item{}, fmt.Errorf("pubDate: %w", err)
		}
		out.Published = published
	}
	for i, enclosure := range in.Enclosures {
		parsed, err := enclosureFromRSS(enclosure)
		if err != nil {
			return Item{}, fmt.Errorf("enclosure %d: %w", i, err)
		}
		out.Enclosures = append(out.Enclosures, parsed)
	}
	return out, nil
}

func categoriesFromRSS(categories []rssCategory) []Category {
	if len(categories) == 0 {
		return nil
	}
	out := make([]Category, 0, len(categories))
	for _, category := range categories {
		out = append(out, Category{
			Term:   strings.TrimSpace(category.Value),
			Domain: strings.TrimSpace(category.Domain),
		})
	}
	return out
}

func enclosureFromRSS(in rssEnclosure) (Enclosure, error) {
	length, err := strconv.ParseInt(strings.TrimSpace(in.Length), 10, 64)
	if err != nil {
		return Enclosure{}, fmt.Errorf("length %q: %w", in.Length, err)
	}
	return Enclosure{
		URL:    strings.TrimSpace(in.URL),
		Length: length,
		Type:   strings.TrimSpace(in.Type),
	}, nil
}

func parseRSSPerson(value string) Person {
	value = strings.TrimSpace(value)
	if value == "" {
		return Person{}
	}
	if open := strings.LastIndex(value, " ("); open > 0 && strings.HasSuffix(value, ")") {
		email := strings.TrimSpace(value[:open])
		name := strings.TrimSpace(strings.TrimSuffix(value[open+2:], ")"))
		return Person{Name: name, Email: email}
	}
	if strings.Contains(value, "@") && !strings.ContainsAny(value, " \t\r\n") {
		return Person{Email: value}
	}
	return Person{Name: value}
}

func atomDocumentFeed(doc atomFeed) (*Feed, error) {
	f := &Feed{
		Title:            atomTextValue(doc.Title),
		Description:      atomTextPointerValue(doc.Subtitle),
		ID:               strings.TrimSpace(doc.ID),
		Language:         strings.TrimSpace(doc.Lang),
		Copyright:        atomTextPointerValue(doc.Rights),
		Generator:        atomGeneratorValue(doc.Generator),
		GeneratorURI:     atomGeneratorURI(doc.Generator),
		GeneratorVersion: atomGeneratorVersion(doc.Generator),
		Authors:          peopleFromAtom(doc.Authors),
		Categories:       categoriesFromAtom(doc.Categories),
		Items:            make([]Item, 0, len(doc.Entries)),
	}
	f.Link = atomHref(doc.Links, "alternate")
	f.Self = atomHref(doc.Links, "self")
	if doc.Logo != "" {
		f.Image = &Image{
			URL:   strings.TrimSpace(doc.Logo),
			Title: f.Title,
			Link:  f.Link,
		}
	}
	if strings.TrimSpace(doc.Updated) != "" {
		updated, err := parseAtomDate(doc.Updated)
		if err != nil {
			return nil, fmt.Errorf("feed: Atom feed updated: %w", err)
		}
		f.Updated = updated
	}
	for i, entry := range doc.Entries {
		item, err := itemFromAtom(entry)
		if err != nil {
			return nil, fmt.Errorf("feed: Atom entry %d: %w", i, err)
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}

func itemFromAtom(in atomEntry) (Item, error) {
	out := Item{
		Title:      atomTextValue(in.Title),
		ID:         strings.TrimSpace(in.ID),
		Link:       atomHref(in.Links, "alternate"),
		Authors:    peopleFromAtom(in.Authors),
		Categories: categoriesFromAtom(in.Categories),
		Summary:    atomTextPointerValue(in.Summary),
		Enclosures: make([]Enclosure, 0),
	}
	if strings.TrimSpace(in.Updated) != "" {
		updated, err := parseAtomDate(in.Updated)
		if err != nil {
			return Item{}, fmt.Errorf("updated: %w", err)
		}
		out.Updated = updated
	}
	if strings.TrimSpace(in.Published) != "" {
		published, err := parseAtomDate(in.Published)
		if err != nil {
			return Item{}, fmt.Errorf("published: %w", err)
		}
		out.Published = published
	}
	if in.Content != nil {
		out.Content = contentFromAtom(*in.Content)
	}
	for i, link := range in.Links {
		if atomLinkRel(link) != "enclosure" {
			continue
		}
		enclosure, err := enclosureFromAtom(link)
		if err != nil {
			return Item{}, fmt.Errorf("enclosure link %d: %w", i, err)
		}
		out.Enclosures = append(out.Enclosures, enclosure)
	}
	if len(out.Enclosures) == 0 {
		out.Enclosures = nil
	}
	return out, nil
}

func peopleFromAtom(people []atomPerson) []Person {
	if len(people) == 0 {
		return nil
	}
	out := make([]Person, 0, len(people))
	for _, person := range people {
		out = append(out, Person{
			Name:  strings.TrimSpace(person.Name),
			URI:   strings.TrimSpace(person.URI),
			Email: strings.TrimSpace(person.Email),
		})
	}
	return out
}

func categoriesFromAtom(categories []atomCategory) []Category {
	if len(categories) == 0 {
		return nil
	}
	out := make([]Category, 0, len(categories))
	for _, category := range categories {
		out = append(out, Category{
			Term:   strings.TrimSpace(category.Term),
			Domain: strings.TrimSpace(category.Scheme),
			Label:  strings.TrimSpace(category.Label),
		})
	}
	return out
}

func contentFromAtom(content atomContent) Content {
	typ := strings.TrimSpace(content.Type)
	if typ == "" {
		typ = ContentTypeText
	}
	if typ == ContentTypeXHTML {
		return Content{Type: typ, Value: strings.TrimSpace(content.InnerXML)}
	}
	return Content{Type: typ, Value: content.Value}
}

func enclosureFromAtom(link atomLink) (Enclosure, error) {
	length := int64(0)
	if strings.TrimSpace(link.Length) != "" {
		parsed, err := strconv.ParseInt(strings.TrimSpace(link.Length), 10, 64)
		if err != nil {
			return Enclosure{}, fmt.Errorf("length %q: %w", link.Length, err)
		}
		length = parsed
	}
	return Enclosure{
		URL:    strings.TrimSpace(link.Href),
		Length: length,
		Type:   strings.TrimSpace(link.Type),
	}, nil
}

func atomHref(links []atomLink, rel string) string {
	for _, link := range links {
		if atomLinkRel(link) == rel {
			return strings.TrimSpace(link.Href)
		}
	}
	return ""
}

func atomLinkRel(link atomLink) string {
	rel := strings.TrimSpace(link.Rel)
	if rel == "" {
		return "alternate"
	}
	return rel
}

func atomTextValue(text atomText) string {
	if strings.TrimSpace(text.Value) != "" || strings.TrimSpace(text.InnerXML) == "" {
		return strings.TrimSpace(text.Value)
	}
	return strings.TrimSpace(textFromXML(text.InnerXML))
}

func atomTextPointerValue(text *atomText) string {
	if text == nil {
		return ""
	}
	return atomTextValue(*text)
}

func atomGeneratorValue(generator *atomGenerator) string {
	if generator == nil {
		return ""
	}
	return strings.TrimSpace(generator.Value)
}

func atomGeneratorURI(generator *atomGenerator) string {
	if generator == nil {
		return ""
	}
	return strings.TrimSpace(generator.URI)
}

func atomGeneratorVersion(generator *atomGenerator) string {
	if generator == nil {
		return ""
	}
	return strings.TrimSpace(generator.Version)
}

func parseAtomDate(value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func parseRSSDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		"Mon, 2 Jan 2006 15:04:05 MST",
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 02 Jan 2006 15:04 MST",
		"Mon, 2 Jan 2006 15:04 MST",
		"02 Jan 2006 15:04:05 MST",
		"02 Jan 2006 15:04:05 -0700",
		"02 Jan 2006 15:04 MST",
		"02 Jan 2006 15:04 -0700",
	}
	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return t.UTC(), nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

func textFromXML(raw string) string {
	decoder := xml.NewDecoder(strings.NewReader("<root>" + raw + "</root>"))
	var b strings.Builder
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		if data, ok := token.(xml.CharData); ok {
			if b.Len() > 0 && needsSpace(b.String(), string(data)) {
				b.WriteByte(' ')
			}
			b.WriteString(string(data))
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func needsSpace(existing, next string) bool {
	if existing == "" || next == "" {
		return false
	}
	last := rune(existing[len(existing)-1])
	first := []rune(next)[0]
	return !unicode.IsSpace(last) && !unicode.IsSpace(first)
}
