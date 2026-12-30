package internal

import (
	"context"
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
)

const (
	// SeriesSeparatorDefault is placed between the series and the code when
	// nothing else says how to join them.
	SeriesSeparatorDefault = "-"
	// SeriesSeparatorNone is the option value that joins the series and the
	// code without any character in between.
	SeriesSeparatorNone = "none"
)

// regimeSeriesSeparators lists the countries whose rules fix how a document
// number is written, whatever format the document is sent in.
var regimeSeriesSeparators = map[l10n.TaxCountryCode]string{
	// "<type> <series>/<number>", as reported in the SAF-T (gobl.pt.saft).
	l10n.PT.Tax(): "/",
	// The DIAN number is the authorised prefix followed directly by the
	// consecutive number.
	l10n.CO.Tax(): "",
}

// addonSeriesSeparators lists the formats that report the series and code
// joined into a single number, with the separator their converter uses. The
// printed number has to match the reported one. Each entry is an addon key
// without its version.
//
// Formats that send the series and code as separate fields are left out, so
// the number is free to follow the options: mx-cfdi, br-nfe, br-nfse,
// es-tbai, es-facturae and gr-mydata.
var addonSeriesSeparators = []struct {
	addon string
	sep   string
}{
	{"cz-eet", "/"},
	{"ar-arca", "-"},
	{"es-verifactu", "-"},
	{"es-sii", "-"},
	{"it-sdi", "-"},
	{"pl-favat", "-"},
	{"ro-efactura", "-"},
	{"fi-finvoice", "-"},
	// Sent as UBL or CII, where gobl.ubl and gobl.cii join with a dash.
	{"eu-en16931", "-"},
	{"de-xrechnung", "-"},
	{"de-zugferd", "-"},
	{"fr-facturx", "-"},
	{"fr-choruspro", "-"},
	{"fr-ctc", "-"},
	{"fr-ctc-flow2", "-"},
	{"fr-ctc-flow6", "-"},
	{"fr-ctc-flow10", "-"},
	{"dk-oioubl", "-"},
	{"sa-zatca", "-"},
	{"hr-eracun", "-"},
}

// JoinCode provides the series and code as a single string, such as
// "INV-001". Nothing is added when there is no series or no code.
//
// The separator is the one the document's country or format fixes, see
// FixedSeriesSeparator. Only when neither does is the separator taken from
// the options in the context, with a dash by default.
func JoinCode(ctx context.Context, doc Document, series, code cbc.Code) string {
	if series == cbc.CodeEmpty || code == cbc.CodeEmpty {
		return series.String() + code.String()
	}
	return series.String() + seriesSeparator(ctx, doc) + code.String()
}

func seriesSeparator(ctx context.Context, doc Document) string {
	if sep, ok := FixedSeriesSeparator(doc); ok {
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

// FixedSeriesSeparator provides the separator between the series and the
// code that the document's country or format fixes, and false when neither
// does. The country comes first: its rules apply whatever the format.
func FixedSeriesSeparator(doc Document) (string, bool) {
	if doc == nil {
		return "", false
	}
	if sep, ok := regimeSeriesSeparators[doc.GetRegime().Country.Code().Tax()]; ok {
		return sep, true
	}
	for _, key := range doc.GetAddons() {
		for _, f := range addonSeriesSeparators {
			if strings.HasPrefix(key.String(), f.addon+"-v") {
				return f.sep, true
			}
		}
	}
	return "", false
}
