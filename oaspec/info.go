package oaspec

import (
	"github.com/guregu/null/v6"
)

type Info struct {
	InfoObject
	SpecExtensions
}

type InfoObject struct {
	Title          string              `json:"title"`
	Summary        string              `json:"summary,omitzero"`
	Description    string              `json:"description,omitzero"`
	TermsOfService string              `json:"termsOfService,omitzero"`
	Contact        null.Value[Contact] `json:"contact,omitzero"`
	License        null.Value[License] `json:"license,omitzero"`
	Version        string              `json:"version"`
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
	Name       string `json:"name"`
	Identifier string `json:"identifier,omitzero"`
	URL        string `json:"url,omitzero"`
}

var (
	LicenseMIT        = License{Name: "MIT License", Identifier: "MIT"}
	LicenseApache20   = License{Name: "Apache License 2.0", Identifier: "Apache-2.0"}
	LicenseBSD2Clause = License{Name: `BSD 2-Clause "Simplified" License`, Identifier: "BSD-2-Clause"}
	LicenseBSD3Clause = License{Name: `BSD 3-Clause "New" or "Revised" License`, Identifier: "BSD-3-Clause"}
	LicenseISC        = License{Name: "ISC License", Identifier: "ISC"}
	LicenseMPL20      = License{Name: "Mozilla Public License 2.0", Identifier: "MPL-2.0"}
	LicenseGPL30      = License{Name: "GNU General Public License v3.0 only", Identifier: "GPL-3.0-only"}
	LicenseAGPL30     = License{Name: "GNU Affero General Public License v3.0 only", Identifier: "AGPL-3.0-only"}
)
