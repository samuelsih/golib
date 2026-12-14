package oaspec

import (
	"github.com/guregu/null/v6"
)

type WithTags struct {
	Tags []*Tag `json:"tags,omitzero"`
}

func (o *WithTags) AddTag(t *Tag) {
	if t == nil {
		return
	}
	o.Tags = append(o.Tags, t)
}

func NewTag(name string) *Tag {
	return &Tag{Name: name}
}

type Tag struct {
	TagObject
	SpecExtensions
}

type TagObject struct {
	Name         string                  `json:"name"`
	Description  string                  `json:"description,omitzero"`
	ExternalDocs null.Value[ExternalDoc] `json:"externalDocs,omitzero"`
}
