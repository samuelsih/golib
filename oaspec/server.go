package oaspec

func NewServer(url string) *Server {
	s := &Server{}
	s.URL = url
	return s
}

type WithServers struct {
	Servers []*Server `json:"servers,omitzero"`
}

func (o *WithServers) AddServer(s *Server) {
	if s == nil {
		return
	}
	o.Servers = append(o.Servers, s)
}

type Server struct {
	ServerObject
	SpecExtensions
}

type ServerObject struct {
	URL         string                     `json:"url"`
	Description string                     `json:"description,omitzero"`
	Variables   map[string]*ServerVariable `json:"variables,omitzero"`
}

func (o *ServerObject) AddVariable(key string, v *ServerVariable) {
	if v == nil {
		return
	}
	if o.Variables == nil {
		o.Variables = make(map[string]*ServerVariable)
	}
	o.Variables[key] = v
}

func NewServerVariable(defaultValue string) *ServerVariable {
	return &ServerVariable{Default: defaultValue}
}

type ServerVariable struct {
	ServerVariableObject
	SpecExtensions
}

type ServerVariableObject struct {
	Default     string   `json:"default"`
	Enum        []string `json:"enum,omitzero"`
	Description string   `json:"description,omitzero"`
}
