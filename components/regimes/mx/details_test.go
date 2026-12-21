package mx

import (
	"testing"

	"github.com/invopop/gobl.html/internal"
	cfdi "github.com/invopop/gobl.mx.cfdi/addon"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func globalInvoice() *bill.Invoice {
	inv := &bill.Invoice{
		Tax: &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				cfdi.ExtKeyDocType:      "I",
				cfdi.ExtKeyGlobalPeriod: "04",
				cfdi.ExtKeyGlobalMonth:  "03",
				cfdi.ExtKeyGlobalYear:   "2025",
			}),
		},
	}
	inv.SetTags(cfdi.TagGlobal)
	return inv
}

func TestExtValueText(t *testing.T) {
	t.Run("code in the catalogue", func(t *testing.T) {
		assert.Equal(t, "601 – General de Ley Personas Morales", ExtValueText(cfdi.ExtKeyFiscalRegime, "601"))
		assert.Equal(t, "S01 – Sin efectos fiscales", ExtValueText(cfdi.ExtKeyUse, "S01"))
		assert.Equal(t, "PUE – Pago en una sola exhibición", ExtValueText(cfdi.ExtKeyPaymentMethod, "PUE"))
	})
	t.Run("code without a name", func(t *testing.T) {
		assert.Equal(t, "26015", ExtValueText(cfdi.ExtKeyIssuePlace, "26015"))
		assert.Equal(t, "999", ExtValueText(cfdi.ExtKeyFiscalRegime, "999"))
	})
	t.Run("extension of another addon", func(t *testing.T) {
		assert.Equal(t, "11001", ExtValueText("co-dian-municipality", "11001"))
	})
}

func TestAdaptCustomer(t *testing.T) {
	t.Run("global invoice without customer", func(t *testing.T) {
		cus := AdaptCustomer(internal.DocumentFor(globalInvoice()), nil)
		require.NotNil(t, cus)
		assert.Equal(t, "PÚBLICO EN GENERAL", cus.Name)
		assert.Equal(t, "XAXX010101000", cus.TaxID.Code.String())
		assert.Equal(t, "616", cus.Ext.Get(cfdi.ExtKeyFiscalRegime).String())
		assert.Equal(t, "S01", cus.Ext.Get(cfdi.ExtKeyUse).String())
		assert.Empty(t, cus.Addresses, "no place of issue to report")
	})
	t.Run("fiscal address is the place of issue", func(t *testing.T) {
		inv := globalInvoice()
		inv.Tax.Ext = inv.Tax.Ext.Set(cfdi.ExtKeyIssuePlace, "26015")
		cus := AdaptCustomer(internal.DocumentFor(inv), nil)
		require.Len(t, cus.Addresses, 1)
		assert.Equal(t, "26015", cus.Addresses[0].Code.String())
	})
	t.Run("place of issue falls back on the supplier", func(t *testing.T) {
		inv := globalInvoice()
		inv.Supplier = &org.Party{
			Ext: tax.ExtensionsOf(cbc.CodeMap{cfdi.ExtKeyIssuePlace: "44100"}),
		}
		cus := AdaptCustomer(internal.DocumentFor(inv), nil)
		require.Len(t, cus.Addresses, 1)
		assert.Equal(t, "44100", cus.Addresses[0].Code.String())
	})
	t.Run("existing customer is kept", func(t *testing.T) {
		cus := &org.Party{Name: "Cliente"}
		assert.Same(t, cus, AdaptCustomer(internal.DocumentFor(globalInvoice()), cus))
	})
	t.Run("invoice without the global tag", func(t *testing.T) {
		assert.Nil(t, AdaptCustomer(internal.DocumentFor(&bill.Invoice{}), nil))
	})
}

func TestGlobalPeriodText(t *testing.T) {
	assert.Equal(t, "Mensual · Marzo 2025", globalPeriodText(globalInvoice()))
	assert.Empty(t, globalPeriodText(&bill.Invoice{}))

	inv := globalInvoice()
	inv.Tax.Ext = inv.Tax.Ext.Set(cfdi.ExtKeyGlobalMonth, "99")
	assert.Equal(t, "Mensual · 99 2025", globalPeriodText(inv), "unknown codes are shown as they are")
}

func TestPaymentMeansText(t *testing.T) {
	zero := num.MakeAmount(0, 2)
	due := num.MakeAmount(1000, 2)
	advances := []*pay.Record{
		{Amount: num.MakeAmount(100, 2), Ext: tax.ExtensionsOf(cbc.CodeMap{cfdi.ExtKeyPaymentMeans: "03"})},
		{Amount: num.MakeAmount(900, 2), Ext: tax.ExtensionsOf(cbc.CodeMap{cfdi.ExtKeyPaymentMeans: "01"})},
	}

	t.Run("paid invoice uses the largest advance", func(t *testing.T) {
		inv := globalInvoice()
		inv.Payment = &bill.PaymentDetails{Advances: advances}
		inv.Totals = &bill.Totals{Due: &zero}
		assert.Equal(t, "01 – Efectivo", paymentMeansText(inv))
	})
	t.Run("inverted credit note uses the largest advance", func(t *testing.T) {
		inv := globalInvoice()
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Payment = &bill.PaymentDetails{Advances: []*pay.Record{
			{Amount: num.MakeAmount(-100, 2), Ext: tax.ExtensionsOf(cbc.CodeMap{cfdi.ExtKeyPaymentMeans: "03"})},
			{Amount: num.MakeAmount(-900, 2), Ext: tax.ExtensionsOf(cbc.CodeMap{cfdi.ExtKeyPaymentMeans: "01"})},
		}}
		inv.Totals = &bill.Totals{Due: &zero}
		assert.Equal(t, "01 – Efectivo", paymentMeansText(inv))
	})
	t.Run("unpaid invoice is to be defined", func(t *testing.T) {
		inv := globalInvoice()
		inv.Payment = &bill.PaymentDetails{Advances: advances}
		inv.Totals = &bill.Totals{Due: &due}
		assert.Equal(t, "99 – Por definir", paymentMeansText(inv))
	})
	t.Run("invoice without payment is to be defined", func(t *testing.T) {
		assert.Equal(t, "99 – Por definir", paymentMeansText(globalInvoice()))
	})
	t.Run("invoice not prepared for CFDI", func(t *testing.T) {
		assert.Empty(t, paymentMeansText(&bill.Invoice{}))
	})
}
