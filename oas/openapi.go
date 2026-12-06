package oas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/guregu/null/v6"
)

// OpenAPI is the root OpenAPI Object of an OpenAPI 3.1 document.
type OpenAPI struct {
	Version           string                              `json:"openapi"`
	Info              OAInfo                              `json:"info"`
	JSONSchemaDialect string                              `json:"jsonSchemaDialect,omitzero"`
	Servers           []OAServer                          `json:"servers,omitempty"`
	Paths             OAPaths                             `json:"paths,omitempty"`
	Webhooks          map[string]OARefT[OAPathItem]       `json:"webhooks,omitempty"`
	Components        null.Value[OAComponents]            `json:"components,omitzero"`
	Security          []OASecurityRequirement             `json:"security,omitempty"`
	Tags              []OATag                             `json:"tags,omitempty"`
	ExternalDocs      null.Value[OAExternalDocumentation] `json:"externalDocs,omitzero"`
	Extensions        map[string]any                      `json:"-"`
}

// OAInfo describes the API metadata.
type OAInfo struct {
	Title          string                `json:"title"`
	Summary        string                `json:"summary,omitzero"`
	Description    string                `json:"description,omitzero"`
	TermsOfService string                `json:"termsOfService,omitzero"`
	Contact        null.Value[OAContact] `json:"contact,omitzero"`
	License        null.Value[OALicense] `json:"license,omitzero"`
	Version        string                `json:"version"`
	Extensions     map[string]any        `json:"-"`
}

// OAContact is the contact information for the API.
type OAContact struct {
	Name       string         `json:"name,omitzero"`
	URL        string         `json:"url,omitzero"`
	Email      string         `json:"email,omitzero"`
	Extensions map[string]any `json:"-"`
}

// OALicense is the license information for the API.
type OALicense struct {
	Name       string         `json:"name"`
	Identifier string         `json:"identifier,omitzero"`
	URL        string         `json:"url,omitzero"`
	Extensions map[string]any `json:"-"`
}

// SPDX license presets.
var (
	OALicenseMIT        = OALicense{Name: "MIT License", Identifier: "MIT"}
	OALicenseApache20   = OALicense{Name: "Apache License 2.0", Identifier: "Apache-2.0"}
	OALicenseBSD2Clause = OALicense{Name: `BSD 2-Clause "Simplified" License`, Identifier: "BSD-2-Clause"}
	OALicenseBSD3Clause = OALicense{Name: `BSD 3-Clause "New" or "Revised" License`, Identifier: "BSD-3-Clause"}
	OALicenseISC        = OALicense{Name: "ISC License", Identifier: "ISC"}
	OALicenseMPL20      = OALicense{Name: "Mozilla Public License 2.0", Identifier: "MPL-2.0"}
	OALicenseGPL30      = OALicense{Name: "GNU General Public License v3.0 only", Identifier: "GPL-3.0-only"}
	OALicenseAGPL30     = OALicense{Name: "GNU Affero General Public License v3.0 only", Identifier: "AGPL-3.0-only"}
)

// OAExternalDocumentation points to additional external documentation.
type OAExternalDocumentation struct {
	Description string         `json:"description,omitzero"`
	URL         string         `json:"url"`
	Extensions  map[string]any `json:"-"`
}

// OATag adds metadata to a group of operations.
type OATag struct {
	Name         string                              `json:"name"`
	Description  string                              `json:"description,omitzero"`
	ExternalDocs null.Value[OAExternalDocumentation] `json:"externalDocs,omitzero"`
	Extensions   map[string]any                      `json:"-"`
}

// OAServer describes a server that hosts the API.
type OAServer struct {
	URL         string                      `json:"url"`
	Description string                      `json:"description,omitzero"`
	Variables   map[string]OAServerVariable `json:"variables,omitempty"`
	Extensions  map[string]any              `json:"-"`
}

// OAServerVariable is a variable for server URL template substitution.
type OAServerVariable struct {
	Enum        []string       `json:"enum,omitempty"`
	Default     string         `json:"default"`
	Description string         `json:"description,omitzero"`
	Extensions  map[string]any `json:"-"`
}

// OAPaths maps a relative path to an OAPathItem.
type OAPaths map[string]OARefT[OAPathItem]

// OACallback maps a runtime expression to an OAPathItem.
type OACallback map[string]OARefT[OAPathItem]

// OAPathItem describes the operations available on a single path.
type OAPathItem struct {
	Summary     string                  `json:"summary,omitzero"`
	Description string                  `json:"description,omitzero"`
	Get         null.Value[OAOperation] `json:"get,omitzero"`
	Put         null.Value[OAOperation] `json:"put,omitzero"`
	Post        null.Value[OAOperation] `json:"post,omitzero"`
	Delete      null.Value[OAOperation] `json:"delete,omitzero"`
	Options     null.Value[OAOperation] `json:"options,omitzero"`
	Head        null.Value[OAOperation] `json:"head,omitzero"`
	Patch       null.Value[OAOperation] `json:"patch,omitzero"`
	Trace       null.Value[OAOperation] `json:"trace,omitzero"`
	Servers     []OAServer              `json:"servers,omitempty"`
	Parameters  []OARefT[OAParameter]   `json:"parameters,omitempty"`
	Extensions  map[string]any          `json:"-"`
}

// OAOperation describes a single API operation on a path.
type OAOperation struct {
	Tags         []string                            `json:"tags,omitempty"`
	Summary      string                              `json:"summary,omitzero"`
	Description  string                              `json:"description,omitzero"`
	ExternalDocs null.Value[OAExternalDocumentation] `json:"externalDocs,omitzero"`
	OperationID  string                              `json:"operationId,omitzero"`
	Parameters   []OARefT[OAParameter]               `json:"parameters,omitempty"`
	RequestBody  OARefT[OARequestBody]               `json:"requestBody,omitzero"`
	Responses    OAResponses                         `json:"responses,omitempty"`
	Callbacks    map[string]OARefT[OACallback]       `json:"callbacks,omitempty"`
	Deprecated   bool                                `json:"deprecated,omitzero"`
	Security     []OASecurityRequirement             `json:"security,omitempty"`
	Servers      []OAServer                          `json:"servers,omitempty"`
	Extensions   map[string]any                      `json:"-"`
}

// OAComponents holds reusable objects for the API.
type OAComponents struct {
	Schemas         map[string]OARefT[OASchema]         `json:"schemas,omitempty"`
	Responses       map[string]OARefT[OAResponse]       `json:"responses,omitempty"`
	Parameters      map[string]OARefT[OAParameter]      `json:"parameters,omitempty"`
	Examples        map[string]OARefT[OAExample]        `json:"examples,omitempty"`
	RequestBodies   map[string]OARefT[OARequestBody]    `json:"requestBodies,omitempty"`
	Headers         map[string]OARefT[OAHeader]         `json:"headers,omitempty"`
	SecuritySchemes map[string]OARefT[OASecurityScheme] `json:"securitySchemes,omitempty"`
	Links           map[string]OARefT[OALink]           `json:"links,omitempty"`
	Callbacks       map[string]OARefT[OACallback]       `json:"callbacks,omitempty"`
	PathItems       map[string]OARefT[OAPathItem]       `json:"pathItems,omitempty"`
	Extensions      map[string]any                      `json:"-"`
}

// OAParameterIn is the location of an operation parameter.
type OAParameterIn string

const (
	OAParameterInQuery  OAParameterIn = "query"
	OAParameterInHeader OAParameterIn = "header"
	OAParameterInPath   OAParameterIn = "path"
	OAParameterInCookie OAParameterIn = "cookie"
)

// OAParameterStyle is the serialization style of a parameter.
type OAParameterStyle string

const (
	OAParameterStyleMatrix         OAParameterStyle = "matrix"
	OAParameterStyleLabel          OAParameterStyle = "label"
	OAParameterStyleForm           OAParameterStyle = "form"
	OAParameterStyleSimple         OAParameterStyle = "simple"
	OAParameterStyleSpaceDelimited OAParameterStyle = "spaceDelimited"
	OAParameterStylePipeDelimited  OAParameterStyle = "pipeDelimited"
	OAParameterStyleDeepObject     OAParameterStyle = "deepObject"
)

// OAParameter describes a single operation parameter.
type OAParameter struct {
	Name            string                       `json:"name"`
	In              OAParameterIn                `json:"in"`
	Description     string                       `json:"description,omitzero"`
	Required        bool                         `json:"required,omitzero"`
	Deprecated      bool                         `json:"deprecated,omitzero"`
	AllowEmptyValue bool                         `json:"allowEmptyValue,omitzero"`
	Style           OAParameterStyle             `json:"style,omitzero"`
	Explode         null.Bool                    `json:"explode,omitzero"`
	AllowReserved   bool                         `json:"allowReserved,omitzero"`
	Schema          OARefT[OASchema]             `json:"schema,omitzero"`
	Example         any                          `json:"example,omitzero"`
	Examples        map[string]OARefT[OAExample] `json:"examples,omitempty"`
	Content         map[string]OAMediaType       `json:"content,omitempty"`
	Extensions      map[string]any               `json:"-"`
}

// OAHeader describes a response header. It follows the OAParameter object without
// name and in.
type OAHeader struct {
	Description     string                       `json:"description,omitzero"`
	Required        bool                         `json:"required,omitzero"`
	Deprecated      bool                         `json:"deprecated,omitzero"`
	AllowEmptyValue bool                         `json:"allowEmptyValue,omitzero"`
	Style           OAParameterStyle             `json:"style,omitzero"`
	Explode         null.Bool                    `json:"explode,omitzero"`
	AllowReserved   bool                         `json:"allowReserved,omitzero"`
	Schema          OARefT[OASchema]             `json:"schema,omitzero"`
	Example         any                          `json:"example,omitzero"`
	Examples        map[string]OARefT[OAExample] `json:"examples,omitempty"`
	Content         map[string]OAMediaType       `json:"content,omitempty"`
	Extensions      map[string]any               `json:"-"`
}

// OARequestBody describes a single request body.
type OARequestBody struct {
	Description string                 `json:"description,omitzero"`
	Content     map[string]OAMediaType `json:"content"`
	Required    bool                   `json:"required,omitzero"`
	Extensions  map[string]any         `json:"-"`
}

// OAMediaType describes a request or response body for a given media type.
type OAMediaType struct {
	Schema     OARefT[OASchema]             `json:"schema,omitzero"`
	Example    any                          `json:"example,omitzero"`
	Examples   map[string]OARefT[OAExample] `json:"examples,omitempty"`
	Encoding   map[string]OAEncoding        `json:"encoding,omitempty"`
	Extensions map[string]any               `json:"-"`
}

// OAEncoding describes a single encoding definition for a request body.
type OAEncoding struct {
	ContentType   string                      `json:"contentType,omitzero"`
	Headers       map[string]OARefT[OAHeader] `json:"headers,omitempty"`
	Style         OAParameterStyle            `json:"style,omitzero"`
	Explode       null.Bool                   `json:"explode,omitzero"`
	AllowReserved bool                        `json:"allowReserved,omitzero"`
	Extensions    map[string]any              `json:"-"`
}

// OAResponses maps an HTTP status code, or "default", to an OAResponse.
type OAResponses map[string]OARefT[OAResponse]

// OAResponse describes a single response from an API operation.
type OAResponse struct {
	Description string                      `json:"description"`
	Headers     map[string]OARefT[OAHeader] `json:"headers,omitempty"`
	Content     map[string]OAMediaType      `json:"content,omitempty"`
	Links       map[string]OARefT[OALink]   `json:"links,omitempty"`
	Extensions  map[string]any              `json:"-"`
}

// OALink describes a design-time link for a response.
type OALink struct {
	OperationRef string               `json:"operationRef,omitzero"`
	OperationID  string               `json:"operationId,omitzero"`
	Parameters   map[string]any       `json:"parameters,omitempty"`
	RequestBody  any                  `json:"requestBody,omitzero"`
	Description  string               `json:"description,omitzero"`
	Server       null.Value[OAServer] `json:"server,omitzero"`
	Extensions   map[string]any       `json:"-"`
}

// OAExample is an example of a request or response payload.
type OAExample struct {
	Summary       string         `json:"summary,omitzero"`
	Description   string         `json:"description,omitzero"`
	Value         any            `json:"value,omitzero"`
	ExternalValue string         `json:"externalValue,omitzero"`
	Extensions    map[string]any `json:"-"`
}

// OASchema is a JSON Schema 2020-12 schema with the OpenAPI additions.
type OASchema struct {
	ID            string                      `json:"$id,omitzero"`
	Schema        string                      `json:"$schema,omitzero"`
	Anchor        string                      `json:"$anchor,omitzero"`
	DynamicRef    string                      `json:"$dynamicRef,omitzero"`
	DynamicAnchor string                      `json:"$dynamicAnchor,omitzero"`
	Vocabulary    map[string]bool             `json:"$vocabulary,omitempty"`
	Comment       string                      `json:"$comment,omitzero"`
	Defs          map[string]OARefT[OASchema] `json:"$defs,omitempty"`

	AllOf                 []OARefT[OASchema]          `json:"allOf,omitempty"`
	AnyOf                 []OARefT[OASchema]          `json:"anyOf,omitzero"`
	OneOf                 []OARefT[OASchema]          `json:"oneOf,omitzero"`
	Not                   OARefT[OASchema]            `json:"not,omitzero"`
	If                    OARefT[OASchema]            `json:"if,omitzero"`
	Then                  OARefT[OASchema]            `json:"then,omitzero"`
	Else                  OARefT[OASchema]            `json:"else,omitzero"`
	DependentSchemas      map[string]OARefT[OASchema] `json:"dependentSchemas,omitempty"`
	PrefixItems           []OARefT[OASchema]          `json:"prefixItems,omitempty"`
	Items                 OARefT[OASchema]            `json:"items,omitzero"`
	Contains              OARefT[OASchema]            `json:"contains,omitzero"`
	Properties            map[string]OARefT[OASchema] `json:"properties,omitempty"`
	PatternProperties     map[string]OARefT[OASchema] `json:"patternProperties,omitempty"`
	AdditionalProperties  OABoolOrSchema              `json:"additionalProperties,omitzero"`
	PropertyNames         OARefT[OASchema]            `json:"propertyNames,omitzero"`
	UnevaluatedItems      OARefT[OASchema]            `json:"unevaluatedItems,omitzero"`
	UnevaluatedProperties OABoolOrSchema              `json:"unevaluatedProperties,omitzero"`

	Type              OAStrings           `json:"type,omitempty"`
	Enum              []any               `json:"enum,omitzero"`
	Const             any                 `json:"const,omitzero"`
	MultipleOf        null.Float          `json:"multipleOf,omitzero"`
	Maximum           null.Float          `json:"maximum,omitzero"`
	ExclusiveMaximum  null.Float          `json:"exclusiveMaximum,omitzero"`
	Minimum           null.Float          `json:"minimum,omitzero"`
	ExclusiveMinimum  null.Float          `json:"exclusiveMinimum,omitzero"`
	MaxLength         null.Int            `json:"maxLength,omitzero"`
	MinLength         null.Int            `json:"minLength,omitzero"`
	Pattern           string              `json:"pattern,omitzero"`
	MaxItems          null.Int            `json:"maxItems,omitzero"`
	MinItems          null.Int            `json:"minItems,omitzero"`
	UniqueItems       bool                `json:"uniqueItems,omitzero"`
	MaxContains       null.Int            `json:"maxContains,omitzero"`
	MinContains       null.Int            `json:"minContains,omitzero"`
	MaxProperties     null.Int            `json:"maxProperties,omitzero"`
	MinProperties     null.Int            `json:"minProperties,omitzero"`
	Required          []string            `json:"required,omitempty"`
	DependentRequired map[string][]string `json:"dependentRequired,omitempty"`

	Format           string           `json:"format,omitzero"`
	ContentEncoding  string           `json:"contentEncoding,omitzero"`
	ContentMediaType string           `json:"contentMediaType,omitzero"`
	ContentSchema    OARefT[OASchema] `json:"contentSchema,omitzero"`
	Title            string           `json:"title,omitzero"`
	Description      string           `json:"description,omitzero"`
	Default          any              `json:"default,omitzero"`
	Deprecated       bool             `json:"deprecated,omitzero"`
	ReadOnly         bool             `json:"readOnly,omitzero"`
	WriteOnly        bool             `json:"writeOnly,omitzero"`
	Examples         []any            `json:"examples,omitempty"`

	Discriminator null.Value[OADiscriminator]         `json:"discriminator,omitzero"`
	ExternalDocs  null.Value[OAExternalDocumentation] `json:"externalDocs,omitzero"`
	Example       any                                 `json:"example,omitzero"` // Deprecated in favor of Examples.

	Extensions map[string]any `json:"-"`
}

// OADiscriminator helps distinguish between schemas during validation.
type OADiscriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping,omitempty"`
	Extensions   map[string]any    `json:"-"`
}

// OABoolOrSchema holds a JSON Schema that is either a boolean or a schema.
type OABoolOrSchema struct {
	Bool   null.Bool
	Schema OARefT[OASchema]
}

// MarshalJSONTo writes the boolean if valid, otherwise the schema.
func (b OABoolOrSchema) MarshalJSONTo(enc *jsontext.Encoder) error {
	switch {
	case b.Bool.Valid:
		return json.MarshalEncode(enc, b.Bool.Bool)
	case b.Schema.Ref != nil || b.Schema.Value != nil:
		return json.MarshalEncode(enc, b.Schema)
	default:
		return enc.WriteValue(jsontext.Value("null"))
	}
}

// UnmarshalJSONFrom decodes either a boolean or a schema.
func (b *OABoolOrSchema) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	switch dec.PeekKind() {
	case jsontext.KindTrue, jsontext.KindFalse:
		var v bool
		if err := json.UnmarshalDecode(dec, &v); err != nil {
			return err
		}
		*b = OABoolOrSchema{Bool: null.BoolFrom(v)}
		return nil
	case jsontext.KindNull:
		*b = OABoolOrSchema{}
		return dec.SkipValue()
	default:
		var s OARefT[OASchema]
		if err := json.UnmarshalDecode(dec, &s); err != nil {
			return err
		}
		*b = OABoolOrSchema{Schema: s}
		return nil
	}
}

// OAStrings holds a JSON Schema type: one type name or several.
type OAStrings []string

// MarshalJSONTo writes one name as a string and several as an array.
func (s OAStrings) MarshalJSONTo(enc *jsontext.Encoder) error {
	if len(s) == 1 {
		return json.MarshalEncode(enc, s[0])
	}
	return json.MarshalEncode(enc, []string(s))
}

// UnmarshalJSONFrom accepts either a single string or an array of strings.
func (s *OAStrings) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == jsontext.KindString {
		var one string
		if err := json.UnmarshalDecode(dec, &one); err != nil {
			return err
		}
		*s = OAStrings{one}
		return nil
	}
	var many []string
	if err := json.UnmarshalDecode(dec, &many); err != nil {
		return err
	}
	*s = many
	return nil
}

// OASecuritySchemeType is the type of a security scheme.
type OASecuritySchemeType string

const (
	OASecuritySchemeTypeAPIKey        OASecuritySchemeType = "apiKey"
	OASecuritySchemeTypeHTTP          OASecuritySchemeType = "http"
	OASecuritySchemeTypeMutualTLS     OASecuritySchemeType = "mutualTLS"
	OASecuritySchemeTypeOAuth2        OASecuritySchemeType = "oauth2"
	OASecuritySchemeTypeOpenIDConnect OASecuritySchemeType = "openIdConnect"
)

// OASecuritySchemeIn is the location of an API key.
type OASecuritySchemeIn string

const (
	OASecuritySchemeInQuery  OASecuritySchemeIn = "query"
	OASecuritySchemeInHeader OASecuritySchemeIn = "header"
	OASecuritySchemeInCookie OASecuritySchemeIn = "cookie"
)

// OASecurityScheme describes a security scheme for the API.
type OASecurityScheme struct {
	Type             OASecuritySchemeType     `json:"type"`
	Description      string                   `json:"description,omitzero"`
	Name             string                   `json:"name,omitzero"`
	In               OASecuritySchemeIn       `json:"in,omitzero"`
	Scheme           string                   `json:"scheme,omitzero"`
	BearerFormat     string                   `json:"bearerFormat,omitzero"`
	Flows            null.Value[OAOAuthFlows] `json:"flows,omitzero"`
	OpenIDConnectURL string                   `json:"openIdConnectUrl,omitzero"`
	Extensions       map[string]any           `json:"-"`
}

// OAOAuthFlows lists the supported OAuth 2.0 flows.
type OAOAuthFlows struct {
	Implicit          null.Value[OAOAuthFlow] `json:"implicit,omitzero"`
	Password          null.Value[OAOAuthFlow] `json:"password,omitzero"`
	ClientCredentials null.Value[OAOAuthFlow] `json:"clientCredentials,omitzero"`
	AuthorizationCode null.Value[OAOAuthFlow] `json:"authorizationCode,omitzero"`
	Extensions        map[string]any          `json:"-"`
}

// OAOAuthFlow is the configuration of a single OAuth 2.0 flow.
type OAOAuthFlow struct {
	AuthorizationURL string            `json:"authorizationUrl,omitzero"`
	TokenURL         string            `json:"tokenUrl,omitzero"`
	RefreshURL       string            `json:"refreshUrl,omitzero"`
	Scopes           map[string]string `json:"scopes"`
	Extensions       map[string]any    `json:"-"`
}

// OASecurityRequirement maps a security scheme name to the scopes required.
type OASecurityRequirement map[string][]string

// OAReference is an OpenAPI Reference Object.
type OAReference struct {
	Ref         string `json:"$ref"`
	Summary     string `json:"summary,omitzero"`
	Description string `json:"description,omitzero"`
}

// OARefT holds either an inline value of type T or an OAReference.
type OARefT[T any] struct {
	Ref   *OAReference
	Value *T
}

// MarshalJSONTo writes the reference if set, otherwise the inline value.
func (r OARefT[T]) MarshalJSONTo(enc *jsontext.Encoder) error {
	switch {
	case r.Ref != nil:
		return json.MarshalEncode(enc, r.Ref)
	case r.Value != nil:
		return json.MarshalEncode(enc, r.Value)
	default:
		return enc.WriteValue(jsontext.Value("null"))
	}
}

// UnmarshalJSONFrom decodes a Reference when a $ref member is present.
func (r *OARefT[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() == jsontext.KindNull {
		*r = OARefT[T]{}
		return dec.SkipValue()
	}
	if dec.PeekKind() != jsontext.KindBeginObject {
		var v T
		if err := json.UnmarshalDecode(dec, &v); err != nil {
			return err
		}
		*r = OARefT[T]{Value: &v}
		return nil
	}

	raw, err := dec.ReadValue()
	if err != nil {
		return err
	}

	var probe struct {
		Ref jsontext.Value `json:"$ref"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return err
	}
	if probe.Ref.Kind() == jsontext.KindString {
		var ref OAReference
		if err := json.Unmarshal(raw, &ref); err != nil {
			return err
		}
		*r = OARefT[T]{Ref: &ref}
		return nil
	}

	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	*r = OARefT[T]{Value: &v}
	return nil
}
