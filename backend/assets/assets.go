// Package assets embeds the bundled default font (Poppins, OFL) and the
// default Typst templates seeded into every new tenant.
package assets

import "embed"

//go:embed fonts/poppins/*.ttf fonts/poppins/OFL.txt
var Fonts embed.FS

//go:embed templates/estimate.typ
var EstimateTemplate string

//go:embed templates/invoice.typ
var InvoiceTemplate string

// DefaultTemplate returns the built-in template source for a document type.
func DefaultTemplate(docType string) string {
	if docType == "invoice" {
		return InvoiceTemplate
	}
	return EstimateTemplate
}

// PreviousDefaults lists SHA-256 hashes of earlier built-in template sources.
// Templates whose current version is still one of these (i.e. never customised)
// are upgraded to the current built-in source on deploy. When a built-in
// template changes, add the hash of the old source here.
var PreviousDefaults = map[string][]string{
	"estimate": {"2a06d68747badafab4687d46e2338865f6cb12c046801522a185a533d8363bc4"},
	"invoice":  {"4f0c6dc42730e21a081e66affd8e9e00e1d604c91144a57567a8e1dc8c39288b"},
}
