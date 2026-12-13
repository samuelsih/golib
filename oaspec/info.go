package oas

type Info struct {
	InfoObject
	SpecExtensions
}

type InfoObject struct {
	Title          string `json:"title"`
	Description    string `json:"description,omitzero"`
	TermsOfService string `json:"termsOfService,omitzero"`
	*Contact       `json:"contact,omitzero"`
	*License       `json:"license,omitzero"`
	Version        string `json:"version"`
}

type Contact struct {
	ContactObject
	SpecExtensions
}

type ContactObject struct {
	Name  string `json:"name,omitzero"`
	URL   string `json:"url,omitzero"`
	Email string `json:"email,omitzero"`
}

type License struct {
	LicenseObject
	SpecExtensions
}

type LicenseObject struct {
	Name string `json:"name"`
	URL  string `json:"url,omitzero"`
}
