package oaspec

import (
	"net/url"
	"testing"

	"github.com/guregu/null/v6"
)

func TestTag(t *testing.T) {
	g := NewCaseGroup("Tag")

	g.It("empty", `{"name":""}`, Tag{})

	g.It("with external docs", `{"name":"tag","externalDocs":{"description":"google","url":"//google.com"}}`, func() *Tag {
		t := NewTag("tag")
		t.ExternalDocs = null.ValueFrom(ExternalDoc{
			URL:         (&url.URL{Host: "google.com"}).String(),
			Description: "google",
		})
		return t
	}())

	g.Run(t)
}
