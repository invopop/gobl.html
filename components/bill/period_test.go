package bill

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/invopop/gobl.html/internal"
	srclocales "github.com/invopop/gobl.html/locales"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPeriodText(t *testing.T) {
	locales := new(i18n.Locales)
	require.NoError(t, locales.LoadWithDefault(srclocales.Content, "en"))

	ctxFor := func(code, scope string) context.Context {
		l := locales.Get(i18n.Code(code))
		require.NotNil(t, l)
		ctx := internal.WithOptions(context.Background(), &internal.Opts{
			CalFormatter: &internal.CalFormatter{Date: "2006-01-02", Time: "15:04:05", Location: time.UTC},
		})
		return i18n.WithScope(l.WithContext(ctx), scope)
	}
	render := func(ctx context.Context, dlv *bill.DeliveryDetails) string {
		buf := new(bytes.Buffer)
		require.NoError(t, deliveryDate(dlv).Render(ctx, buf))
		return buf.String()
	}

	start := cal.NewDate(2026, 11, 28)
	same := cal.NewDate(2026, 11, 28)
	end := cal.NewDate(2026, 11, 30)

	full := &cal.Period{Start: start, End: end}
	single := &cal.Period{Start: start, End: same}
	from := &cal.Period{Start: start}
	until := &cal.Period{End: end}

	const (
		linesScope   = "billing.invoice.lines"
		summaryScope = "billing.invoice.summary"
		invoiceScope = "billing.invoice"
	)

	t.Run("line periods", func(t *testing.T) {
		en := ctxFor("en", linesScope)
		assert.Equal(t, "2026-11-28 to 2026-11-30", periodText(en, full, ".period_range"))
		assert.Equal(t, "2026-11-28", periodText(en, single, ".period_range"))
		assert.Equal(t, "from 2026-11-28", periodText(en, from, ".period_range"))
		assert.Equal(t, "until 2026-11-30", periodText(en, until, ".period_range"))
		assert.Empty(t, periodText(en, nil, ".period_range"))
		assert.Empty(t, periodText(en, &cal.Period{}, ".period_range"))

		de := ctxFor("de", linesScope)
		assert.Equal(t, "2026-11-28 bis 2026-11-30", periodText(de, full, ".period_range"))
		assert.Equal(t, "2026-11-28", periodText(de, single, ".period_range"))
		assert.Equal(t, "ab 2026-11-28", periodText(de, from, ".period_range"))
		assert.Equal(t, "bis 2026-11-30", periodText(de, until, ".period_range"))
	})

	t.Run("order periods", func(t *testing.T) {
		en := ctxFor("en", summaryScope)
		assert.Equal(t, "2026-11-28 to 2026-11-30", periodText(en, full, ".order_period_range"))
		assert.Equal(t, "2026-11-28", periodText(en, single, ".order_period_range"))
		assert.Equal(t, "from 2026-11-28", periodText(en, from, ".order_period_range"))
		assert.Equal(t, "until 2026-11-30", periodText(en, until, ".order_period_range"))
	})

	t.Run("delivery periods", func(t *testing.T) {
		en := ctxFor("en", invoiceScope)
		assert.Contains(t, render(en, &bill.DeliveryDetails{Period: full}), "Delivery date: 2026-11-28 to 2026-11-30")
		assert.Contains(t, render(en, &bill.DeliveryDetails{Period: single}), "Delivery date: 2026-11-28<")
		assert.Contains(t, render(en, &bill.DeliveryDetails{Period: from}), "Delivery date: from 2026-11-28<")
		assert.Contains(t, render(en, &bill.DeliveryDetails{Period: until}), "Delivery date: until 2026-11-30<")
		assert.Contains(t, render(en, &bill.DeliveryDetails{Date: start}), "Delivery date: 2026-11-28<")
		assert.Empty(t, render(en, &bill.DeliveryDetails{}))
	})

	t.Run("every locale, with and without start and end dates", func(t *testing.T) {
		periods := map[string]*cal.Period{"full": full, "single": single, "from": from, "until": until}
		for _, code := range srclocales.Codes() {
			for name, p := range periods {
				texts := []string{
					periodText(ctxFor(code, linesScope), p, ".period_range"),
					periodText(ctxFor(code, summaryScope), p, ".order_period_range"),
					render(ctxFor(code, invoiceScope), &bill.DeliveryDetails{Period: p}),
				}
				for _, txt := range texts {
					assert.NotEmpty(t, txt, "locale %q, %s period", code, name)
					assert.NotContains(t, txt, "!(MISSING", "locale %q, %s period", code, name)
					assert.Equal(t, p.Start != nil, bytes.Contains([]byte(txt), []byte("2026-11-28")), "locale %q, %s period start: %s", code, name, txt)
					assert.Equal(t, p.End != nil && p != single, bytes.Contains([]byte(txt), []byte("2026-11-30")), "locale %q, %s period end: %s", code, name, txt)
					if p == single {
						assert.Equal(t, 1, bytes.Count([]byte(txt), []byte("2026-11-28")), "locale %q, date repeated: %s", code, txt)
					}
				}
			}
		}
	})
}
