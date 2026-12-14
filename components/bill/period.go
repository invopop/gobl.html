package bill

import (
	"context"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/invopop/gobl.html/components/t"
	"github.com/invopop/gobl/cal"
)

// Translation keys shared by every period, for those that are open-ended.
const (
	periodFromKey  = "period.from"
	periodUntilKey = "period.until"
)

// Arguments expected by the period translations.
const (
	periodStartArg = "start"
	periodEndArg   = "end"
)

// periodSingleDate provides the date to show for periods that cover a single
// day, or nil if the period is open-ended or spans more than one day.
func periodSingleDate(p *cal.Period) *cal.Date {
	if p == nil || p.Start == nil || p.End == nil {
		return nil
	}
	if p.Start.Date != p.End.Date {
		return nil
	}
	return p.Start
}

// periodOpenText provides the localized text for a period with only a start
// ("from ...") or only an end ("until ...") date, or an empty string if the
// period has both dates or none.
func periodOpenText(ctx context.Context, p *cal.Period) string {
	switch {
	case p == nil:
		return ""
	case p.Start != nil && p.End == nil:
		return i18n.T(ctx, periodFromKey, i18n.M{periodStartArg: t.Localize(ctx, p.Start)})
	case p.Start == nil && p.End != nil:
		return i18n.T(ctx, periodUntilKey, i18n.M{periodEndArg: t.Localize(ctx, p.End)})
	}
	return ""
}

// periodText provides the localized dates of a period, avoiding repeated or
// dangling dates: a single date is shown when the period starts and ends on
// the same day, and "from" or "until" texts when only one of the dates is
// present. Complete ranges are formatted using the provided translation key,
// expected to accept the "start" and "end" arguments.
func periodText(ctx context.Context, p *cal.Period, rangeKey string) string {
	if p == nil {
		return ""
	}
	if d := periodSingleDate(p); d != nil {
		return t.Localize(ctx, d)
	}
	if txt := periodOpenText(ctx, p); txt != "" {
		return txt
	}
	if p.Start == nil && p.End == nil {
		return ""
	}
	return i18n.T(ctx, rangeKey, i18n.M{
		periodStartArg: t.Localize(ctx, p.Start),
		periodEndArg:   t.Localize(ctx, p.End),
	})
}
