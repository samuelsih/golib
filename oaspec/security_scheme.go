package oas

type WithSecuritySchemes struct {
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitzero"`
}

func (o *WithSecuritySchemes) AddSecurityScheme(name string, ss *SecurityScheme) {
	if ss == nil {
		return
	}
	if o.SecuritySchemes == nil {
		o.SecuritySchemes = make(map[string]*SecurityScheme)
	}
	o.SecuritySchemes[name] = ss
}

type WithSecurityRequirement struct {
	Security []*SecurityRequirement `json:"security,omitzero"`
}

func (o *WithSecurityRequirement) AddSecurityRequirement(sr *SecurityRequirement) {
	if sr == nil {
		return
	}
	o.Security = append(o.Security, sr)
}

type SecurityRequirement map[string][]string

func NewAPIKeySecurityScheme(name string, in Position) *SecurityScheme {
	return &SecurityScheme{
		Type: SecurityTypeAPIKey,
		Name: name,
		In:   in,
	}
}

func NewHTTPSecurityScheme(scheme string, bearerFormat string) *SecurityScheme {
	if bearerFormat != "" {
		scheme = "bearer"
	}
	return &SecurityScheme{
		Type:         SecurityTypeHttp,
		Scheme:       scheme,
		BearerFormat: bearerFormat,
	}
}

func NewOAuth2SecurityScheme(oauthFlowsObject OAuthFlowsObject) *SecurityScheme {
	return &SecurityScheme{
		Type: SecurityTypeOAuth2,
		Flows: &OAuthFlows{
			OAuthFlowsObject: oauthFlowsObject,
		},
	}
}

func NewOpenIdConnectSecurityScheme(openIdConnectUrl string) *SecurityScheme {
	return &SecurityScheme{
		Type:             SecurityTypeOpenIdConnect,
		OpenIdConnectUrl: openIdConnectUrl,
	}
}

type SecurityScheme struct {
	SecuritySchemeObject
	SpecExtensions
}

type SecuritySchemeObject struct {
	Type             SecurityType `json:"type"`
	Description      string       `json:"description,omitzero"`
	Name             string       `json:"name,omitzero"`
	In               Position     `json:"in,omitzero"`
	Scheme           string       `json:"scheme,omitzero"`
	BearerFormat     string       `json:"bearerFormat,omitzero"`
	Flows            *OAuthFlows  `json:"flows,omitzero"`
	OpenIdConnectUrl string       `json:"openIdConnectUrl,omitzero"`
}

type SecurityType string

const (
	SecurityTypeAPIKey        SecurityType = "apiKey"
	SecurityTypeHttp          SecurityType = "http"
	SecurityTypeOAuth2        SecurityType = "oauth2"
	SecurityTypeOpenIdConnect SecurityType = "openIdConnect"
)

type OAuthFlows struct {
	OAuthFlowsObject
	SpecExtensions
}

type OAuthFlowsObject struct {
	Implicit          *OAuthFlow `json:"implicit,omitzero"`
	Password          *OAuthFlow `json:"password,omitzero"`
	ClientCredentials *OAuthFlow `json:"clientCredentials,omitzero"`
	AuthorizationCode *OAuthFlow `json:"authorizationCode,omitzero"`
}

func NewOAuthFlow(authorizationURL string, tokenURL string, refreshURL string, scopes map[string]string) *OAuthFlow {
	return &OAuthFlow{
		AuthorizationURL: authorizationURL,
		TokenURL:         tokenURL,
		RefreshURL:       refreshURL,
		Scopes:           scopes,
	}
}

type OAuthFlow struct {
	OAuthFlowObject
	SpecExtensions
}

type OAuthFlowObject struct {
	AuthorizationURL string            `json:"authorizationUrl"`
	TokenURL         string            `json:"tokenUrl"`
	RefreshURL       string            `json:"refreshUrl,omitzero"`
	Scopes           map[string]string `json:"scopes"`
}
