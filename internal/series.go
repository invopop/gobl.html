package internal

import (
	"context"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
)

const (
	// SeriesSeparatorDefault is placed between the series and the code when
	// no other separator has been configured.
	SeriesSeparatorDefault = "-"
	// SeriesSeparatorNone is the option value that joins the series and the
	// code without any character in between.
	SeriesSeparatorNone = "none"
)

// JoinCode provides the series and code as a single string, such as
// "INV-001". The separator comes from the options in the context, unless the
// document's regime requires a specific format, as Portugal does. Nothing is
// added when there is no series or no code.
func JoinCode(ctx context.Context, doc Document, series, code cbc.Code) string {
	if series == cbc.CodeEmpty || code == cbc.CodeEmpty {
		return series.String() + code.String()
	}
	return series.String() + seriesSeparator(ctx, doc) + code.String()
}

func seriesSeparator(ctx context.Context, doc Document) string {
	if sep, ok := regimeSeriesSeparator(doc); ok {
		return sep
	}
	opts := Options(ctx)
	if opts == nil {
		return SeriesSeparatorDefault
	}
	switch opts.SeriesSeparator {
	case "":
		return SeriesSeparatorDefault
	case SeriesSeparatorNone:
		return ""
	default:
		return opts.SeriesSeparator
	}
}

// regimeSeriesSeparator provides the separator a regime requires between the
// series and the code, which no option may override.
func regimeSeriesSeparator(doc Document) (string, bool) {
	if doc == nil {
		return "", false
	}
	switch doc.GetRegime().Country.Code().Tax() {
	case l10n.PT.Tax():
		// Portuguese documents must be numbered "<series>/<number>".
		return "/", true
	}
	return "", false
}
