// Package zsourcedocs embeds the in-house product documentation so the server
// can answer questions about the features of the version it is running.
//
// The pages started as a copy of the upstream documentation (same section
// layout, same page names) so product_docs.go and the category list keep
// working unchanged; only the wording is maintained locally from now on.
// Site build assets (homepage, sample data, images) are not embedded — the
// tools only return Markdown.
package zsourcedocs

import "embed"

// Pages holds the Markdown pages, named "<section>/<page>.md".
//
//go:embed 01-getting-started/*.md 02-architecture/*.md 03-features/*.md 04-api/*.md
//go:embed 05-clients/*.md 06-development/*.md 07-releases/*.md
var Pages embed.FS
