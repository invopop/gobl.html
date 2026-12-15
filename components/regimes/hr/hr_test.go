package hr

import (
	"testing"

	"github.com/invopop/gobl.html/internal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func fiscalizedInvoice(series, code cbc.Code, ext tax.Extensions) internal.Document {
	return internal.DocumentFor(&bill.Invoice{
		Series:   series,
		Code:     code,
		Supplier: &org.Party{Name: "Invopop d.o.o.", Ext: ext},
	})
}

func TestInvoiceNumber(t *testing.T) {
	labels := tax.ExtensionsOf(cbc.CodeMap{
		extKeyPremises:             "POS1",
		extKeyDevice:               "1",
		"hr-fiskal-sequence-scope": "P",
	})

	t.Run("numbered per premises", func(t *testing.T) {
		doc := fiscalizedInvoice("POS1", "1001", labels)
		assert.Equal(t, "1001/POS1/1", InvoiceNumber(doc))
	})

	t.Run("numbered per device", func(t *testing.T) {
		perDevice := labels.Set("hr-fiskal-sequence-scope", "N")
		doc := fiscalizedInvoice("POS1/1", "1001", perDevice)
		assert.Equal(t, "1001/POS1/1", InvoiceNumber(doc))
	})

	t.Run("draft with no code", func(t *testing.T) {
		doc := fiscalizedInvoice("POS1", "", labels)
		assert.Empty(t, InvoiceNumber(doc))
	})

	t.Run("without the device label", func(t *testing.T) {
		doc := fiscalizedInvoice("POS1", "1001", tax.MakeExtensions().Set(extKeyPremises, "POS1"))
		assert.Empty(t, InvoiceNumber(doc))
	})

	t.Run("not fiscalized", func(t *testing.T) {
		doc := internal.DocumentFor(&bill.Invoice{
			Series:   "INV",
			Code:     "1001",
			Supplier: &org.Party{Name: "Invopop S.L."},
		})
		assert.Empty(t, InvoiceNumber(doc))
	})
}
