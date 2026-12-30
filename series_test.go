package goblhtml_test

import (
	"context"
	"testing"

	goblhtml "github.com/invopop/gobl.html"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithSeriesSeparator(t *testing.T) {
	tests := []struct {
		name    string
		example string
		sep     string
		want    string
	}{
		{"default", "us-invoice.json", "", "FAKE-0001"},
		{"free with no addon", "us-invoice-seller.json", "/", "FAKE/0001"},
		{"free with no addon, none", "us-invoice-identities.json", goblhtml.SeriesSeparatorNone, "FAKE0001"},
		{"free when sent as separate fields", "mx-sat-invoice-global.json", " ", "GLOBAL 0001"},
		{"fixed by the country", "co-dian-invoice.json", "-", "SETT1041282"},
		{"fixed by the format", "es-verifactu-credit-note.adjustment.es.json", "/", "CN-0131232328387092873491782093478910237840917283904710923874"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, err := loadExample(tt.example)
			require.NoError(t, err)
			out, err := goblhtml.Render(context.Background(), env, goblhtml.WithSeriesSeparator(tt.sep))
			require.NoError(t, err)
			assert.Contains(t, string(out), tt.want)
		})
	}
}
