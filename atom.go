package feed

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

const atomNamespace = "http://www.w3.org/2005/Atom"

// ValidateAtom validates the shared feed for Atom 1.0 output.
func (f Feed) ValidateAtom() error {
	var problems []string
	if strings.TrimSpace(f.Title) == "" {
		problems = append(problems, "feed title is required")
	}
	if atomID(f.ID, f.Link) == "" {
		problems = append(problems, "feed id or link is required")
	}
	if f.Updated.IsZero() {
		problems = append(problems, "feed updated time is required")
	}
	validateCategories("feed", f.Categories, &problems)
	if len(f.Authors) > 0 {
		validatePeople("feed author", f.Authors, &problems)
	}
	hasFeedAuthor := hasUsablePerson(f.Authors)
	for i, item := range f.Items {
		if strings.TrimSpace(item.Title) == "" {
			problems = append(problems, fmt.Sprintf("item %d title is required", i))
		}
		if atomID(item.ID, item.Link) == "" {
			problems = append(problems, fmt.Sprintf("item %d id or link is required", i))
		}
		if itemUpdated(item).IsZero() {
			problems = append(problems, fmt.Sprintf("item %d updated or published time is required", i))
		}
		if strings.TrimSpace(item.Content.Value) == "" && strings.TrimSpace(item.Link) == "" {
			problems = append(problems, fmt.Sprintf("item %d link is required when content is empty", i))
		}
		if !hasFeedAuthor && !hasUsablePerson(item.Authors) {
			problems = append(problems, fmt.Sprintf("item %d author is required when feed has no author", i))
		}
		if len(item.Authors) > 0 {
			validatePeople(fmt.Sprintf("item %d author", i), item.Authors, &problems)
		}
		validateCategories(fmt.Sprintf("item %d", i), item.Categories, &problems)
		validateContent("Atom", i, item.Content, &problems)
		validateEnclosures(i, item.Enclosures, &problems)
	}
	return validationError("Atom", problems)
}

// MarshalAtom returns the Atom 1.0 XML document.
func (f Feed) MarshalAtom() ([]byte, error) {
	if err := f.ValidateAtom(); err != nil {
		return nil, err
	}
	return marshalXML(f.atomFeed())
}

func (f Feed) atomFeed() atomFeed {
	out := atomFeed{
		XMLNS:      atomNamespace,
		Lang:       f.Language,
		Title:      atomText{Value: f.Title},
		ID:         atomID(f.ID, f.Link),
		Updated:    atomTime(f.Updated),
		Authors:    atomPeople(f.Authors),
		Categories: atomCategories(f.Categories),
		Entries:    make([]atomEntry, 0, len(f.Items)),
	}
	if f.Description != "" {
		out.Subtitle = &atomText{Value: f.Description}
	}
	if f.Copyright != "" {
		out.Rights = &atomText{Value: f.Copyright}
	}
	if f.Generator != "" {
		out.Generator = &atomGenerator{
			URI:     f.GeneratorURI,
			Version: f.GeneratorVersion,
			Value:   f.Generator,
		}
	}
	if f.Image != nil && f.Image.URL != "" {
		out.Logo = f.Image.URL
	}
	if f.Link != "" {
		out.Links = append(out.Links, atomLink{
			Rel:  "alternate",
			Href: f.Link,
		})
	}
	if f.Self != "" {
		out.Links = append(out.Links, atomLink{
			Rel:  "self",
			Type: "application/atom+xml",
			Href: f.Self,
		})
	}
	for _, item := range f.Items {
		out.Entries = append(out.Entries, item.atomEntry())
	}
	return out
}

func (item Item) atomEntry() atomEntry {
	out := atomEntry{
		Title:      atomText{Value: item.Title},
		ID:         atomID(item.ID, item.Link),
		Updated:    atomTime(itemUpdated(item)),
		Authors:    atomPeople(item.Authors),
		Categories: atomCategories(item.Categories),
	}
	if item.Link != "" {
		out.Links = append(out.Links, atomLink{
			Rel:  "alternate",
			Href: item.Link,
		})
	}
	for _, enclosure := range item.Enclosures {
		out.Links = append(out.Links, atomLink{
			Rel:    "enclosure",
			Type:   enclosure.Type,
			Href:   enclosure.URL,
			Length: strconv.FormatInt(enclosure.Length, 10),
		})
	}
	if !item.Published.IsZero() {
		out.Published = atomTime(item.Published)
	}
	if summary := itemSummary(item); summary != "" {
		out.Summary = &atomText{Value: summary}
	}
	if strings.TrimSpace(item.Content.Value) != "" {
		out.Content = atomEntryContent(item.Content)
	}
	return out
}

func atomPeople(people []Person) []atomPerson {
	if len(people) == 0 {
		return nil
	}
	out := make([]atomPerson, 0, len(people))
	for _, person := range people {
		if !usablePerson(person) {
			continue
		}
		name := strings.TrimSpace(person.Name)
		if name == "" {
			name = strings.TrimSpace(person.Email)
		}
		out = append(out, atomPerson{
			Name:  name,
			URI:   person.URI,
			Email: person.Email,
		})
	}
	return out
}

func atomCategories(categories []Category) []atomCategory {
	if len(categories) == 0 {
		return nil
	}
	out := make([]atomCategory, 0, len(categories))
	for _, category := range categories {
		out = append(out, atomCategory{
			Term:   category.Term,
			Scheme: category.Domain,
			Label:  category.Label,
		})
	}
	return out
}

func atomContentType(content Content) string {
	typ := contentType(content)
	switch typ {
	case ContentTypeText:
		return ""
	default:
		return typ
	}
}

func atomEntryContent(content Content) *atomContent {
	out := &atomContent{Type: atomContentType(content)}
	if contentType(content) == ContentTypeXHTML {
		out.InnerXML = content.Value
		return out
	}
	out.Value = content.Value
	return out
}

func validatePeople(scope string, people []Person, problems *[]string) {
	for i, person := range people {
		if !usablePerson(person) {
			*problems = append(*problems, fmt.Sprintf("%s %d name or email is required", scope, i))
		}
	}
}

type atomFeed struct {
	XMLName    xml.Name       `xml:"feed"`
	XMLNS      string         `xml:"xmlns,attr"`
	Lang       string         `xml:"xml:lang,attr,omitempty"`
	Title      atomText       `xml:"title"`
	Subtitle   *atomText      `xml:"subtitle,omitempty"`
	ID         string         `xml:"id"`
	Updated    string         `xml:"updated"`
	Links      []atomLink     `xml:"link,omitempty"`
	Authors    []atomPerson   `xml:"author,omitempty"`
	Categories []atomCategory `xml:"category,omitempty"`
	Rights     *atomText      `xml:"rights,omitempty"`
	Generator  *atomGenerator `xml:"generator,omitempty"`
	Logo       string         `xml:"logo,omitempty"`
	Entries    []atomEntry    `xml:"entry,omitempty"`
}

type atomEntry struct {
	Title      atomText       `xml:"title"`
	ID         string         `xml:"id"`
	Updated    string         `xml:"updated"`
	Published  string         `xml:"published,omitempty"`
	Links      []atomLink     `xml:"link,omitempty"`
	Authors    []atomPerson   `xml:"author,omitempty"`
	Categories []atomCategory `xml:"category,omitempty"`
	Summary    *atomText      `xml:"summary,omitempty"`
	Content    *atomContent   `xml:"content,omitempty"`
}

type atomText struct {
	Type     string `xml:"type,attr,omitempty"`
	Value    string `xml:",chardata"`
	InnerXML string `xml:",innerxml"`
}

type atomContent struct {
	Type     string `xml:"type,attr,omitempty"`
	Value    string `xml:",chardata"`
	InnerXML string `xml:",innerxml"`
}

type atomPerson struct {
	Name  string `xml:"name"`
	URI   string `xml:"uri,omitempty"`
	Email string `xml:"email,omitempty"`
}

type atomCategory struct {
	Term   string `xml:"term,attr"`
	Scheme string `xml:"scheme,attr,omitempty"`
	Label  string `xml:"label,attr,omitempty"`
}

type atomLink struct {
	Rel    string `xml:"rel,attr,omitempty"`
	Type   string `xml:"type,attr,omitempty"`
	Href   string `xml:"href,attr"`
	Length string `xml:"length,attr,omitempty"`
}

type atomGenerator struct {
	URI     string `xml:"uri,attr,omitempty"`
	Version string `xml:"version,attr,omitempty"`
	Value   string `xml:",chardata"`
}
