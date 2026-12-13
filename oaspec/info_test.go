package oas

import (
	"testing"
)

func TestInfo(t *testing.T) {
	g := NewCaseGroup("Info")

	g.It("empty", `{"title":"","version":""}`, Info{})

	g.It("with contact", `{"title":"","contact":{"name":"name","url":"url","email":"email"},"version":""}`, Info{
		Contact: &Contact{
			Name:  "name",
			URL:   "url",
			Email: "email",
		},
	})

	g.It("with licence", `{"title":"","license":{"name":"MIT"},"version":""}`, Info{
		License: &License{
			Name: "MIT",
		},
	})

	g.It("with specification_extensions", `{"title":"","contact":{"x-x":"x"},"license":{"name":"","x-x":"x"},"version":"","x-x":"x"}`, Info{
		Contact: &Contact{
			Extensions: map[string]any{
				"x-x": "x",
			},
		},
		License: &License{
			Extensions: map[string]any{
				"x-x": "x",
			},
		},
		Extensions: map[string]any{
			"x-x": "x",
		},
	})

	g.Run(t)
}
