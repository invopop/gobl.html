package catalog_test

import (
	"context"
	"strings"
	"testing"

	"github.com/invopop/gobl"
	goblhtml "github.com/invopop/gobl.html"
	"github.com/invopop/gobl.html/internal/catalog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScan(t *testing.T) {
	render := func(ctx context.Context, env *gobl.Envelope) ([]byte, error) {
		return goblhtml.Render(ctx, env)
	}
	entries, errs := catalog.Scan(context.Background(), "../../examples", render)
	require.Empty(t, errs)
	require.NotEmpty(t, entries)

	byFile := make(map[string]catalog.Entry, len(entries))
	for _, e := range entries {
		byFile[e.File] = e
	}

	inv := byFile["es-tbai-invoice.json"]
	assert.Equal(t, "tbai invoice", inv.Title)
	assert.Equal(t, "es", inv.Country)
	assert.Equal(t, "invoice", inv.Kind)
	assert.Empty(t, inv.Addons)
	assert.Contains(t, inv.Tags, "qr")
	assert.Equal(t, "EUR", inv.Currency)
	assert.NotZero(t, inv.Lines)

	cn := byFile["es-tbai-credit-note.adjustment.es.json"]
	assert.Equal(t, "credit-note", cn.Kind)
	assert.Equal(t, "es", cn.Locale)
	assert.True(t, cn.AdjustmentMode)
	assert.Contains(t, cn.Tags, "adjustment")
	assert.Contains(t, cn.Tags, "preceding")
	assert.Equal(t, []string{"es-tbai-v1"}, cn.Addons)

	party := byFile["es-party.json"]
	assert.Equal(t, "party", party.Kind)
	assert.Equal(t, "es", party.Country)

	pay := byFile["es-receipt-payment-multi-method.json"]
	assert.Equal(t, "payment", pay.Kind)
	assert.NotEmpty(t, pay.Country, "country comes from the regime, not the file name")

	logo := byFile["ar-arca-invoice-logo.json"]
	assert.Contains(t, logo.Tags, "logo")

	usd := byFile["es-verifactu-invoice-usd.json"]
	assert.Contains(t, usd.Tags, "currency", "foreign currency with exchange rates")
	assert.NotContains(t, byFile["es-verifactu-invoice.json"].Tags, "currency", "home currency")
	assert.Contains(t, byFile["pt-at-order-full.json"].Tags, "currency", "exchange rates in the regime's currency")

	void := byFile["pt-at-invoice.void.json"]
	assert.True(t, void.Void)
	assert.Contains(t, void.Tags, "void")

	ro := byFile["ro-efactura-invoice.ro.json"]
	assert.Equal(t, "ro", ro.Locale, "file name implies the Romanian locale")
	assert.Equal(t, "ro", catalog.LocaleFromName("ro-efactura-invoice.ro.json"))
	assert.Equal(t, "", catalog.LocaleFromName("es-tbai-invoice.json"), "a country prefix is not a locale")

	hidden := byFile["es-verifactu-invoice-full.hidden.json"]
	assert.Equal(t, strings.Join(catalog.HiddenKeys, ","), hidden.Hide)
	assert.Contains(t, hidden.Tags, "hidden")

	snippets := byFile["es-verifactu-invoice-full.snippets.json"]
	assert.Equal(t, catalog.ExampleSnippets, snippets.Snippets)
	assert.Contains(t, snippets.Tags, "snippets")
	assert.Empty(t, byFile["es-verifactu-invoice-full.json"].Snippets)
	require.NoError(t, catalog.ExampleSnippets.Validate())
}

func TestFold(t *testing.T) {
	entries, errs := catalog.Scan(context.Background(), "../../examples", nil)
	require.Empty(t, errs)
	folded := catalog.Fold(entries)
	files := map[string]bool{}
	for _, e := range folded {
		files[e.File] = true
	}
	assert.Less(t, len(folded), len(entries), "variants that render the same page fold away")
	assert.True(t, files["es-verifactu-invoice-full.json"], "the plain name stays")
	assert.False(t, files["es-verifactu-invoice-full.hidden.json"], "its hidden variant folds into it")
	assert.True(t, files["es-verifactu-invoice-full.snippets.json"], "its snippets variant stays, as no option rebuilds the set")
	assert.True(t, files["es-tbai-invoice.json"] && files["es-verifactu-invoice.json"], "same document, different stamps: both stay")
	assert.True(t, files["es-noverifactu-invoice.json"], "same stamp provider, different QR: stays")
}
