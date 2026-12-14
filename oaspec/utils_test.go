package oaspec

import (
	"encoding/json/v2"
	"reflect"
	"testing"

	"github.com/samuelsih/golib/assert"
)

func NewCaseGroup(name string) *group {
	return &group{
		name: name,
	}
}

type group struct {
	name string
	list []*caseItem
}

func (g *group) It(desc string, result string, v any) {
	g.list = append(g.list, &caseItem{
		desc:   desc,
		result: result,
		value:  v,
	})
}

func (g *group) Run(t *testing.T) {
	for i := range g.list {
		item := g.list[i]
		t.Run(item.desc, func(t *testing.T) {
			data, errForMarshal := json.Marshal(item.value, json.Deterministic(true))
			assert.Nil(t, errForMarshal)
			assert.Equal(t, item.result, string(data))

			expectRv := reflect.Indirect(reflect.ValueOf(item.value))
			value := reflect.New(expectRv.Type()).Interface()
			errForUnmarshal := json.Unmarshal([]byte(item.result), value)
			assert.Nil(t, errForUnmarshal)
			if errForUnmarshal != nil {
				t.Logf("%s", errForUnmarshal.Error())
			}
			value = reflect.Indirect(reflect.ValueOf(value)).Interface()
			assert.Equal(t, expectRv.Interface(), value)
		})
	}
}

type caseItem struct {
	value  any
	result string
	desc   string
}
