package internal_test

import (
	"context"
	"testing"

	"github.com/invopop/gobl.html/internal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func seriesCtx(sep string) context.Context {
	return internal.WithOptions(context.Background(), &internal.Opts{SeriesSeparator: sep})
}

func seriesDoc(country string, addons ...cbc.Key) internal.Document {
	return internal.DocumentFor(&bill.Invoice{
		Regime: tax.WithRegime(l10n.TaxCountryCode(country)),
		Addons: tax.WithAddons(addons...),
	})
}

// The series "INV" and code "001" joined in each of the possible ways.
const (
	withDash  = "INV-001"
	withSlash = "INV/001"
	withSpace = "INV 001"
	withNone  = "INV001"
)

// seriesSettings are the values the option can take.
var seriesSettings = []string{"", "-", "/", " ", internal.SeriesSeparatorNone}

func TestJoinCodeFree(t *testing.T) {
	// Nothing fixes the number of these documents, so the option applies.
	free := map[string]internal.Document{
		"no document":     nil,
		"US":              seriesDoc("US"),
		"ES no addon":     seriesDoc("ES"),
		"ES TicketBAI":    seriesDoc("ES", "es-tbai-v1"),
		"ES FacturaE":     seriesDoc("ES", "es-facturae-v3"),
		"MX CFDI":         seriesDoc("MX", "mx-cfdi-v4"),
		"BR NF-e":         seriesDoc("BR", "br-nfe-v4"),
		"BR NFS-e":        seriesDoc("BR", "br-nfse-v1"),
		"GR myDATA":       seriesDoc("EL", "gr-mydata-v1"),
		"unknown addon":   seriesDoc("US", "xx-unknown-v1"),
		"similar addon":   seriesDoc("US", "es-verifactual-v1"),
		"addon no suffix": seriesDoc("US", "it-sdi"),
	}
	for name, doc := range free {
		t.Run(name, func(t *testing.T) {
			_, fixed := internal.FixedSeriesSeparator(doc)
			assert.False(t, fixed)
			assert.Equal(t, withDash, internal.JoinCode(context.Background(), doc, "INV", "001"))
			assert.Equal(t, withDash, internal.JoinCode(seriesCtx(""), doc, "INV", "001"))
			assert.Equal(t, withDash, internal.JoinCode(seriesCtx("-"), doc, "INV", "001"))
			assert.Equal(t, withSlash, internal.JoinCode(seriesCtx("/"), doc, "INV", "001"))
			assert.Equal(t, withSpace, internal.JoinCode(seriesCtx(" "), doc, "INV", "001"))
			assert.Equal(t, withNone, internal.JoinCode(seriesCtx(internal.SeriesSeparatorNone), doc, "INV", "001"))
		})
	}
}

func TestJoinCodeFixed(t *testing.T) {
	// The country or the format fixes the number, whatever the option says.
	tests := []struct {
		name string
		doc  internal.Document
		want string
	}{
		{"PT", seriesDoc("PT"), withSlash},
		{"PT SAF-T", seriesDoc("PT", "pt-saft-v1"), withSlash},
		{"PT over EN 16931", seriesDoc("PT", "eu-en16931-v2017"), withSlash},
		{"CO", seriesDoc("CO"), withNone},
		{"CO DIAN", seriesDoc("CO", "co-dian-v2"), withNone},
		{"CZ EET", seriesDoc("CZ", "cz-eet-v1"), withSlash},
		{"AR ARCA", seriesDoc("AR", "ar-arca-v4"), withDash},
		{"ES VeriFactu", seriesDoc("ES", "es-verifactu-v1"), withDash},
		{"ES SII", seriesDoc("ES", "es-sii-v1"), withDash},
		{"ES TicketBAI and EN 16931", seriesDoc("ES", "es-tbai-v1", "eu-en16931-v2017"), withDash},
		{"IT SDI", seriesDoc("IT", "it-sdi-v1"), withDash},
		{"PL KSeF", seriesDoc("PL", "pl-favat-v3"), withDash},
		{"RO e-Factura", seriesDoc("RO", "eu-en16931-v2017", "ro-efactura-v1"), withDash},
		{"FI Finvoice", seriesDoc("FI", "fi-finvoice-v3"), withDash},
		{"EN 16931", seriesDoc("NL", "eu-en16931-v2017"), withDash},
		{"EN 16931 outside the EU", seriesDoc("US", "eu-en16931-v2017"), withDash},
		{"DE XRechnung", seriesDoc("DE", "de-xrechnung-v3"), withDash},
		{"DE ZUGFeRD", seriesDoc("DE", "de-zugferd-v2"), withDash},
		{"FR Factur-X", seriesDoc("FR", "fr-facturx-v1"), withDash},
		{"FR Chorus Pro", seriesDoc("FR", "fr-choruspro-v1"), withDash},
		{"FR CTC", seriesDoc("FR", "fr-ctc-v1"), withDash},
		{"FR CTC flow 2", seriesDoc("FR", "fr-ctc-flow2-v1"), withDash},
		{"FR CTC flow 6", seriesDoc("FR", "fr-ctc-flow6-v1"), withDash},
		{"FR CTC flow 10", seriesDoc("FR", "fr-ctc-flow10-v1"), withDash},
		{"DK OIOUBL", seriesDoc("DK", "dk-oioubl-v2"), withDash},
		{"SA ZATCA", seriesDoc("SA", "sa-zatca-v1"), withDash},
		{"HR eRačun", seriesDoc("HR", "hr-eracun-v1"), withDash},
		{"a later addon version", seriesDoc("ES", "es-verifactu-v2"), withDash},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, fixed := internal.FixedSeriesSeparator(tt.doc)
			assert.True(t, fixed)
			assert.Equal(t, tt.want, internal.JoinCode(context.Background(), tt.doc, "INV", "001"))
			for _, sep := range seriesSettings {
				assert.Equal(t, tt.want, internal.JoinCode(seriesCtx(sep), tt.doc, "INV", "001"), "with setting %q", sep)
			}
		})
	}
}

func TestJoinCodeNoSeries(t *testing.T) {
	docs := []internal.Document{nil, seriesDoc("US"), seriesDoc("PT"), seriesDoc("CO"), seriesDoc("ES", "es-verifactu-v1")}
	for _, doc := range docs {
		for _, sep := range seriesSettings {
			assert.Equal(t, "001", internal.JoinCode(seriesCtx(sep), doc, "", "001"))
			assert.Equal(t, "INV", internal.JoinCode(seriesCtx(sep), doc, "INV", ""))
		}
	}
}

func TestJoinCodeOtherDocuments(t *testing.T) {
	// Payments, deliveries and orders follow the same rule as invoices.
	pmt := internal.DocumentFor(&bill.Payment{
		Regime: tax.WithRegime("CZ"),
		Addons: tax.WithAddons("cz-eet-v1"),
	})
	assert.Equal(t, "POK/42", internal.JoinCode(seriesCtx("-"), pmt, "POK", "42"))

	dlv := internal.DocumentFor(&bill.Delivery{Regime: tax.WithRegime("PT")})
	assert.Equal(t, "GR A/1", internal.JoinCode(seriesCtx("-"), dlv, "GR A", "1"))

	ord := internal.DocumentFor(&bill.Order{Regime: tax.WithRegime("US")})
	assert.Equal(t, "PO 7", internal.JoinCode(seriesCtx(" "), ord, "PO", "7"))
}
