package websrv

import (
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/samuelsih/golib/slicex"
)

// CookieSchema is a fluent response cookie definition. Cookies map to the
// Set-Cookie response header.
type CookieSchema struct {
	response *RespSchema
	cookie   *responseCookie
}

func (c *CookieSchema) Description(value string) *CookieSchema {
	if c != nil && c.cookie != nil {
		c.cookie.description = value
	}
	return c
}

func (c *CookieSchema) Example(value string) *CookieSchema {
	if c == nil || c.response == nil || c.response.def == nil {
		return c
	}
	entry := c.response.def.headers.ensureSetCookie()
	entry.header.Example = value
	return c
}

type responseCookie struct {
	name        string
	description string
}

type responseCookieSet struct {
	byName map[string]*responseCookie
}

func newResponseCookieSet() responseCookieSet {
	return responseCookieSet{byName: make(map[string]*responseCookie)}
}

func (s *responseCookieSet) ensure(name string, headers *responseHeaderSet) *responseCookie {
	if s.byName == nil {
		s.byName = make(map[string]*responseCookie)
	}
	headers.ensureSetCookie()
	if existing := s.byName[name]; existing != nil {
		return existing
	}

	cookie := &responseCookie{name: name}
	s.byName[name] = cookie
	return cookie
}

func (s responseCookieSet) finalize(headers *responseHeaderSet) {
	if len(s.byName) == 0 {
		return
	}

	entry := headers.ensureSetCookie()
	if entry.header.Description != "" {
		return
	}

	names := slices.Sorted(maps.Keys(s.byName))
	parts := slicex.Transform(names, func(name string) string {
		definition := s.byName[name]
		if definition.description == "" {
			return name
		}
		if len(names) == 1 {
			return definition.description
		}
		return name + ": " + definition.description
	})
	entry.header.Description = strings.Join(parts, ", ")
}

func isHTTPCookieType(t reflect.Type) bool {
	return indirectType(t) == reflect.TypeFor[http.Cookie]()
}
