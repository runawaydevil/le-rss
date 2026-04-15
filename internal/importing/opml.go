package importing

import (
	"context"
	"encoding/xml"
	"io"
	"lerss/internal/domain"
)

type OPML struct {
	XMLName xml.Name `xml:"opml"`
	Head    struct {
		Title string `xml:"title"`
	} `xml:"head"`
	Body struct {
		Outlines []Outline `xml:"outline"`
	} `xml:"body"`
}

type Outline struct {
	Text     string    `xml:"text,attr"`
	Title    string    `xml:"title,attr"`
	Type     string    `xml:"type,attr"`
	XMLURL   string    `xml:"xmlUrl,attr"`
	HTMLURL  string    `xml:"htmlUrl,attr"`
	Outlines []Outline `xml:"outline"` // for nested folders
}

// ParseOPML extracts a raw flattened list of FeedCandidates preserving hierarchical name if possible
func ParseOPML(ctx context.Context, r io.Reader) ([]domain.FeedCandidate, error) {
	var doc OPML
	decoder := xml.NewDecoder(r)
	if err := decoder.Decode(&doc); err != nil {
		return nil, err
	}

	var candidates []domain.FeedCandidate

	var walk func(outlines []Outline, folder string)
	walk = func(outlines []Outline, folder string) {
		for _, o := range outlines {
			if len(o.Outlines) > 0 {
				newFolder := folder
				if newFolder != "" {
					newFolder += "/" + o.Title
				} else {
					newFolder = o.Title
				}
				walk(o.Outlines, newFolder)
			} else if o.XMLURL != "" {
				name := o.Title
				if name == "" {
					name = o.Text
				}
				candidates = append(candidates, domain.FeedCandidate{
					URL:    o.XMLURL,
					Title:  name,
					Format: o.Type,
					Score:  0, // Metadata placeholder for folder categorization later
				})
			}
		}
	}

	walk(doc.Body.Outlines, "")
	return candidates, nil
}
