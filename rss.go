package feed

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// ValidateRSS validates the shared feed for RSS 2.0 output.
func (f Feed) ValidateRSS() error {
	var problems []string
	if strings.TrimSpace(f.Title) == "" {
		problems = append(problems, "feed title is required")
	}
	if strings.TrimSpace(f.Link) == "" {
		problems = append(problems, "feed link is required")
	}
	if strings.TrimSpace(f.Description) == "" {
		problems = append(problems, "feed description is required")
	}
	validateCategories("feed", f.Categories, &problems)
	if f.Image != nil {
		if strings.TrimSpace(f.Image.URL) == "" {
			problems = append(problems, "image url is required")
		}
		if strings.TrimSpace(f.Image.Title) == "" {
			problems = append(problems, "image title is required")
		}
		if strings.TrimSpace(f.Image.Link) == "" {
			problems = append(problems, "image link is required")
		}
	}
	for i, item := range f.Items {
		if strings.TrimSpace(item.Title) == "" && strings.TrimSpace(itemDescription(item)) == "" {
			problems = append(problems, fmt.Sprintf("item %d title or description is required", i))
		}
		validateCategories(fmt.Sprintf("item %d", i), item.Categories, &problems)
		validateEnclosures(i, item.Enclosures, &problems)
	}
	return validationError("RSS", problems)
}

// MarshalRSS returns the RSS 2.0 XML document.
func (f Feed) MarshalRSS() ([]byte, error) {
	if err := f.ValidateRSS(); err != nil {
		return nil, err
	}
	return marshalXML(f.rssDocument())
}

func (f Feed) rssDocument() rssDocument {
	channel := rssChannel{
		Title:       f.Title,
		Link:        f.Link,
		Description: f.Description,
		Language:    f.Language,
		Copyright:   f.Copyright,
		Generator:   f.Generator,
		Categories:  rssCategories(f.Categories),
		Items:       make([]rssItem, 0, len(f.Items)),
	}
	if !f.Published.IsZero() {
		channel.PubDate = rssTime(f.Published)
	}
	if !f.Updated.IsZero() {
		channel.LastBuildDate = rssTime(f.Updated)
	}
	if f.TTL > 0 {
		channel.TTL = strconv.Itoa(f.TTL)
	}
	if f.Image != nil {
		channel.Image = &rssImage{
			URL:         f.Image.URL,
			Title:       f.Image.Title,
			Link:        f.Image.Link,
			Description: f.Image.Description,
			Width:       f.Image.Width,
			Height:      f.Image.Height,
		}
	}
	channel.ManagingEditor = rssFirstPerson(f.Authors)
	for _, item := range f.Items {
		channel.Items = append(channel.Items, item.rssItem())
	}
	return rssDocument{
		Version: "2.0",
		Channel: channel,
	}
}

func (item Item) rssItem() rssItem {
	out := rssItem{
		Title:       item.Title,
		Link:        item.Link,
		Description: itemDescription(item),
		Comments:    item.Comments,
		Categories:  rssCategories(item.Categories),
		Enclosures:  rssEnclosures(item.Enclosures),
	}
	if !item.Published.IsZero() {
		out.PubDate = rssTime(item.Published)
	}
	out.Author = rssFirstPerson(item.Authors)
	if guid := firstNonEmpty(item.ID, item.Link); guid != "" {
		out.GUID = &rssGUID{
			IsPermaLink: strconv.FormatBool(guid == item.Link),
			Value:       guid,
		}
	}
	return out
}

func rssFirstPerson(people []Person) string {
	for _, person := range people {
		if usablePerson(person) {
			return rssPerson(person)
		}
	}
	return ""
}

func rssPerson(person Person) string {
	name := strings.TrimSpace(person.Name)
	email := strings.TrimSpace(person.Email)
	switch {
	case email != "" && name != "":
		return email + " (" + name + ")"
	case email != "":
		return email
	default:
		return name
	}
}

func rssCategories(categories []Category) []rssCategory {
	if len(categories) == 0 {
		return nil
	}
	out := make([]rssCategory, 0, len(categories))
	for _, category := range categories {
		out = append(out, rssCategory{
			Domain: category.Domain,
			Value:  category.Term,
		})
	}
	return out
}

func rssEnclosures(enclosures []Enclosure) []rssEnclosure {
	if len(enclosures) == 0 {
		return nil
	}
	out := make([]rssEnclosure, 0, len(enclosures))
	for _, enclosure := range enclosures {
		out = append(out, rssEnclosure{
			URL:    enclosure.URL,
			Length: strconv.FormatInt(enclosure.Length, 10),
			Type:   enclosure.Type,
		})
	}
	return out
}

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title          string        `xml:"title"`
	Link           string        `xml:"link"`
	Description    string        `xml:"description"`
	Language       string        `xml:"language,omitempty"`
	Copyright      string        `xml:"copyright,omitempty"`
	ManagingEditor string        `xml:"managingEditor,omitempty"`
	PubDate        string        `xml:"pubDate,omitempty"`
	LastBuildDate  string        `xml:"lastBuildDate,omitempty"`
	Categories     []rssCategory `xml:"category,omitempty"`
	Generator      string        `xml:"generator,omitempty"`
	TTL            string        `xml:"ttl,omitempty"`
	Image          *rssImage     `xml:"image,omitempty"`
	Items          []rssItem     `xml:"item,omitempty"`
}

type rssImage struct {
	URL         string `xml:"url"`
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description,omitempty"`
	Width       int    `xml:"width,omitempty"`
	Height      int    `xml:"height,omitempty"`
}

type rssItem struct {
	Title       string         `xml:"title,omitempty"`
	Link        string         `xml:"link,omitempty"`
	Description string         `xml:"description,omitempty"`
	Author      string         `xml:"author,omitempty"`
	Categories  []rssCategory  `xml:"category,omitempty"`
	Comments    string         `xml:"comments,omitempty"`
	Enclosures  []rssEnclosure `xml:"enclosure,omitempty"`
	GUID        *rssGUID       `xml:"guid,omitempty"`
	PubDate     string         `xml:"pubDate,omitempty"`
}

type rssCategory struct {
	Domain string `xml:"domain,attr,omitempty"`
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
