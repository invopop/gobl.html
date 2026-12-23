package bill

import (
	"context"
	"testing"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/invopop/gobl.html/internal"
	srclocales "github.com/invopop/gobl.html/locales"
	"github.com/invopop/gobl/bill"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvoiceTitleLabelInAdjustmentMode(t *testing.T) {
	locales := new(i18n.Locales)
	require.NoError(t, locales.LoadWithDefault(srclocales.Content, "en"))

	inv := &bill.Invoice{Type: bill.InvoiceTypeCreditNote}
	titleFor := func(code string) string {
		l := locales.Get(i18n.Code(code))
		require.NotNil(t, l)
		ctx := internal.WithOptions(l.WithContext(context.Background()), &internal.Opts{AdjustmentMode: true})
		return invoiceTitleLabel(ctx, internal.DocumentFor(inv))
	}

	assert.Equal(t, "Adjustment invoice", titleFor("en"))
	assert.Equal(t, "Factura rectificativa", titleFor("es"))
	assert.Equal(t, "Fatura Retificativa", titleFor("pt"))
}
