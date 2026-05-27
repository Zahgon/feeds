package feeds

import (
	"io"
	"time"
)

type Link struct {
	Href, Rel, Type, Length string
}

type Author struct {
	Name, Email string
}

type Image struct {
	Url, Title, Link string
	Width, Height    int
}

type Enclosure struct {
	Url, Length, Type string
}

type Item struct {
	Title       string
	Link        *Link
	Source      *Link
	Author      *Author
	Description string // used as description in rss, summary in atom
	Id          string // used as guid in rss, id in atom
	IsPermaLink string // an optional parameter for guid in rss
	Updated     time.Time
	Created     time.Time
	Enclosure   *Enclosure
	Content     string
}

type Feed struct {
	Title       string
	Link        *Link
	Description string
	Author      *Author
	Updated     time.Time
	Created     time.Time
	Id          string
	Subtitle    string
	Items       []*Item
	Copyright   string
	Image       *Image
}

// add a new Item to a Feed
func (f *Feed) Add(item *Item) { _ = "STUB: not implemented"; return }

// returns the first non-zero time formatted as a string or ""
func anyTimeFormat(format string, times ...time.Time) string { _ = "STUB: not implemented"; return "" }

// interface used by ToXML to get a object suitable for exporting XML.
type XmlFeed interface {
	FeedXml() interface{}
}

// turn a feed object (either a Feed, AtomFeed, or RssFeed) into xml
// returns an error if xml marshaling fails
func ToXML(feed XmlFeed) (string, error) { _ = "STUB: not implemented"; return "", nil }

// strip empty line from default xml header

// WriteXML writes a feed object (either a Feed, AtomFeed, or RssFeed) as XML into
// the writer. Returns an error if XML marshaling fails.
func WriteXML(feed XmlFeed, w io.Writer) error {
	_ = "STUB: not implemented"

	// write default xml header, without the newline
	return nil
}

// creates an Atom representation of this feed
func (f *Feed) ToAtom() (string, error) { _ = "STUB: not implemented"; return "", nil }

// WriteAtom writes an Atom representation of this feed to the writer.
func (f *Feed) WriteAtom(w io.Writer) error { _ = "STUB: not implemented"; return nil }

// creates an Rss representation of this feed
func (f *Feed) ToRss() (string, error) { _ = "STUB: not implemented"; return "", nil }

// WriteRss writes an RSS representation of this feed to the writer.
func (f *Feed) WriteRss(w io.Writer) error { _ = "STUB: not implemented"; return nil }

// ToJSON creates a JSON Feed representation of this feed
func (f *Feed) ToJSON() (string, error) { _ = "STUB: not implemented"; return "", nil }

// WriteJSON writes an JSON representation of this feed to the writer.
func (f *Feed) WriteJSON(w io.Writer) error { _ = "STUB: not implemented"; return nil }

// Sort sorts the Items in the feed with the given less function.
func (f *Feed) Sort(less func(a, b *Item) bool) { _ = "STUB: not implemented"; return }
