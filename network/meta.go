package network

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/bettercap/bettercap/v2/core"
)

type Meta struct {
	sync.Mutex
	m map[string]interface{}
}

// we want to protect concurrent access to the Meta
// object so the m field needs to be unexported, this
// is to have it in JSON regardless.
type metaJSON struct {
	Values map[string]interface{} `json:"values"`
}

func NewMeta() *Meta {
	return &Meta{
		m: make(map[string]interface{}),
	}
}

func (m *Meta) MarshalJSON() ([]byte, error) {
	m.Lock()
	defer m.Unlock()
	return json.Marshal(metaJSON{Values: m.m})
}

func (m *Meta) UnmarshalJSON(raw []byte) error {
	var doc metaJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	if doc.Values == nil {
		doc.Values = make(map[string]interface{})
	}
	m.Lock()
	m.m = doc.Values
	m.Unlock()
	return nil
}

func (m *Meta) Set(name string, value interface{}) {
	m.Lock()
	defer m.Unlock()
	m.m[name] = value
}

func (m *Meta) Get(name string) interface{} {
	m.Lock()
	defer m.Unlock()

	if v, found := m.m[name]; found {
		return v
	}
	return ""
}

func (m *Meta) GetIntsWith(name string, with int, sorted bool) []int {
	sints := strings.Split(m.Get(name).(string), ",")
	ints := []int{with}

	for _, s := range sints {
		n, err := strconv.Atoi(s)
		if err == nil {
			ints = append(ints, n)
		}
	}

	return core.UniqueInts(ints, sorted)
}

func (m *Meta) SetInts(name string, ints []int) {
	list := make([]string, len(ints))
	for i, n := range ints {
		list[i] = fmt.Sprintf("%d", n)
	}

	m.Set(name, strings.Join(list, ","))
}

func (m *Meta) GetOr(name string, dflt interface{}) interface{} {
	m.Lock()
	defer m.Unlock()

	if v, found := m.m[name]; found {
		return v
	}
	return dflt
}

func (m *Meta) Each(cb func(name string, value interface{})) {
	m.Lock()
	defer m.Unlock()

	for k, v := range m.m {
		cb(k, v)
	}
}

func (m *Meta) Empty() bool {
	m.Lock()
	defer m.Unlock()
	return len(m.m) == 0
}

func (m *Meta) MergeDifferentFields(other *Meta) []string {
	updated := []string{}
	if m == nil || other == nil || m == other {
		return updated
	}

	other.Lock()
	var snapshot map[string]interface{}
	if other.m != nil {
		snapshot = make(map[string]interface{}, len(other.m))
		for k, v := range other.m {
			snapshot[k] = v
		}
	}
	other.Unlock()

	if snapshot == nil {
		return updated
	}

	m.Lock()
	defer m.Unlock()

	if m.m != nil {
		for k, v := range snapshot {
			if !reflect.DeepEqual(m.m[k], v) {
				m.m[k] = v
				updated = append(updated, k)
			}
		}
	}

	return updated
}
