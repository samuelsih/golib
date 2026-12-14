package oaspec

import (
	"testing"

	"github.com/guregu/null/v6"
)

func TestInfo(t *testing.T) {
	g := NewCaseGroup("Info")

	g.It("empty", `{"title":"","version":""}`, Info{})

	g.It("empty contact and license are kept", `{"title":"","contact":{},"license":{"name":""},"version":""}`, Info{
		Contact: null.ValueFrom(Contact{}),
		License: null.ValueFrom(License{}),
	})

	g.It("with contact", `{"title":"","contact":{"name":"name","url":"url","email":"email"},"version":""}`, Info{
		Contact: null.ValueFrom(Contact{
			Name:  "name",
			URL:   "url",
			Email: "email",
		}),
	})

	g.It("with licence", `{"title":"","license":{"name":"MIT"},"version":""}`, Info{
		License: null.ValueFrom(License{
			Name: "MIT",
		}),
	})

	g.It("with specification_extensions", `{"title":"","contact":{"x-x":"x"},"license":{"name":"","x-x":"x"},"version":"","x-x":"x"}`, Info{
		Contact: null.ValueFrom(Contact{
			Extensions: map[string]any{
				"x-x": "x",
			},
		}),
		License: null.ValueFrom(License{
			Extensions: map[string]any{
				"x-x": "x",
			},
		}),
		Extensions: map[string]any{
			"x-x": "x",
		},
	})

	g.Run(t)
}
