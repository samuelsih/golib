package parser

import (
	"strings"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func TestNullRequestGeneration(t *testing.T) {
	source := `package sample

import (
	"time"
	"uuid"

	"github.com/guregu/null/v6"
)

type NullRequest struct {
	Name    null.String           ` + "`query:\"name\"`" + `
	Page    null.Int              ` + "`query:\"page\"`" + `
	Ratio   null.Value[float32]   ` + "`query:\"ratio\"`" + `
	Token   null.Value[uuid.UUID] ` + "`query:\"token\"`" + `
	Flag    null.Bool             ` + "`header:\"x-flag\"`" + `
	Session null.String           ` + "`cookie:\"session\"`" + `
	At      null.Time             ` + "`form:\"at\" timeFormat:\"time.RFC3339\"`" + `
	PathID  null.Int              ` + "`path:\"id\"`" + `
}
`

	request := NewStructFromSource(t, source)
	got := request.GeneratedCode(request.Funcs())

	want := []string{
		`name, err := httpx.QueryParamNullString(req, "name")`,
		`page, err := httpx.QueryParamNullInt(req, "page")`,
		`ratio, err := httpx.QueryParamNullFloat32(req, "ratio")`,
		`token, err := httpx.QueryParamNullUUID(req, "token")`,
		`flag, err := httpx.GetReqHeaderNullBool(req, "x-flag")`,
		`session, err := httpx.CookieNullString(req, "session")`,
		`at, err := httpx.FormValueNullTime(req, "at", time.RFC3339)`,
		`// websrv: null.Int is not supported for path PathID`,
	}

	for _, line := range want {
		assert.True(t, strings.Contains(got, line))
	}
}

func TestNullResponseGeneration(t *testing.T) {
	source := `package sample

import (
	"time"

	"github.com/guregu/null/v6"
)

type NullResponse struct {
	JSONResp
	Count null.Int           ` + "`header:\"count\"`" + `
	Ratio null.Float         ` + "`header:\"ratio\"`" + `
	At    null.Time          ` + "`header:\"at\" timeFormat:\"time.RFC3339\"`" + `
	Flag  null.Value[uint16] ` + "`header:\"flag\"`" + `
}
`

	response := NewStructFromSource(t, source)
	got := response.GeneratedCode(response.Funcs())

	want := []string{
		`httpx.SetRespHeaderNullInt(w, "count", r.Count)`,
		`httpx.SetRespHeaderNullFloat64(w, "ratio", r.Ratio)`,
		`httpx.SetRespHeaderNullTime(w, "at", r.At, time.RFC3339)`,
		`httpx.SetRespHeaderNullUint16(w, "flag", r.Flag)`,
	}

	for _, line := range want {
		assert.True(t, strings.Contains(got, line))
	}
}
