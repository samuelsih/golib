package websrv

import (
	"github.com/guregu/null/v6"
	"github.com/samuelsih/golib/oaspec"
)

// ContentSchema is a fluent builder for one response media type.
type ContentSchema struct {
	mediaType *oaspec.MediaType
}

func (c *ContentSchema) Schema(value *oaspec.Schema) *ContentSchema {
	c.mediaType.Schema = null.ValueFromPtr(value)
	return c
}

func (c *ContentSchema) Example(value any) *ContentSchema {
	c.mediaType.Example = value
	return c
}

func (c *ContentSchema) NamedExample(name string, value any) *ContentSchema {
	if name == "" {
		name = nextExampleName(c.mediaType.Examples)
	}
	c.mediaType.AddExample(name, &oaspec.Example{Value: value})
	return c
}

func (c *ContentSchema) Raw(value *oaspec.MediaType) *ContentSchema {
	if value != nil {
		*c.mediaType = *value
	}
	return c
}

func (c *ContentSchema) Extensions(value map[string]any) *ContentSchema {
	for key, item := range value {
		c.mediaType.AddExtension(key, item)
	}
	return c
}

type responseContentSet struct {
	byMediaType map[string]*oaspec.MediaType
}

func newResponseContentSet() responseContentSet {
	return responseContentSet{byMediaType: make(map[string]*oaspec.MediaType)}
}

func (s *responseContentSet) mediaType(name string) *oaspec.MediaType {
	if s.byMediaType == nil {
		s.byMediaType = make(map[string]*oaspec.MediaType)
	}
	mediaType := s.byMediaType[name]
	if mediaType == nil {
		mediaType = &oaspec.MediaType{}
		s.byMediaType[name] = mediaType
	}
	return mediaType
}

func (s *responseContentSet) set(name string, schema *oaspec.Schema) {
	if s.byMediaType == nil {
		s.byMediaType = make(map[string]*oaspec.MediaType)
	}
	s.byMediaType[name] = oaspec.NewMediaTypeWithSchema(schema)
}

func (s responseContentSet) toMap() map[string]*oaspec.MediaType {
	if len(s.byMediaType) == 0 {
		return nil
	}
	return s.byMediaType
}
