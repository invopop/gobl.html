package internal_test

import (
	"context"
	"testing"

	"github.com/invopop/gobl.html/internal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestJoinCode(t *testing.T) {
	ctxFor := func(sep string) context.Context {
		return internal.WithOptions(context.Background(), &internal.Opts{SeriesSeparator: sep})
	}
	docFor := func(country string) internal.Document {
		return internal.DocumentFor(&bill.Invoice{Regime: tax.WithRegime(l10n.TaxCountryCode(country))})
	}
	es := docFor("ES")

	t.Run("default", func(t *testing.T) {
		assert.Equal(t, "INV-001", internal.JoinCode(ctxFor(""), es, "INV", "001"))
		assert.Equal(t, "INV-001", internal.JoinCode(context.Background(), es, "INV", "001"))
		assert.Equal(t, "INV-001", internal.JoinCode(ctxFor(""), nil, "INV", "001"))
	})
	t.Run("configured", func(t *testing.T) {
		assert.Equal(t, "INV-001", internal.JoinCode(ctxFor("-"), es, "INV", "001"))
		assert.Equal(t, "INV/001", internal.JoinCode(ctxFor("/"), es, "INV", "001"))
		assert.Equal(t, "INV 001", internal.JoinCode(ctxFor(" "), es, "INV", "001"))
		assert.Equal(t, "INV001", internal.JoinCode(ctxFor(internal.SeriesSeparatorNone), es, "INV", "001"))
	})
	t.Run("no series", func(t *testing.T) {
		for _, sep := range []string{"", "-", "/", " ", internal.SeriesSeparatorNone} {
			assert.Equal(t, "001", internal.JoinCode(ctxFor(sep), es, "", "001"))
		}
		assert.Equal(t, "001", internal.JoinCode(ctxFor("-"), docFor("PT"), "", "001"))
	})
	t.Run("regime format wins", func(t *testing.T) {
		pt := docFor("PT")
		for _, sep := range []string{"", "-", " ", internal.SeriesSeparatorNone} {
			assert.Equal(t, "FT SERIES-A/123", internal.JoinCode(ctxFor(sep), pt, "FT SERIES-A", "123"))
		}
	})
}
