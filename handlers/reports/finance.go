// Package reports builds the profit and loss view (lapkeu): daily rows only,
// ordered from today back to the oldest day.
package reports

import (
	"errors"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/services"
)

// jakarta dates the shop's days. Indonesia has no DST, so a fixed +07:00 zone
// is exact and needs no tzdata lookup.
var jakarta = time.FixedZone("WIB", 7*60*60)

// timestampLayouts parse database or JSON timestamps that carry a clock time.
var timestampLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
}

// PeriodFilters is the date range a lapkeu request asks about.
type PeriodFilters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// DailyReportResponse exposes only the daily series ordered from today to oldest.
type DailyReportResponse struct {
	Daily []services.FinanceDaily `json:"daily"`
}

// Finance returns only the daily series ordered from today to the oldest day.
// Without a from/to pair it reads the tenant's whole history (bounded); with a
// pair it reads that window. Summary and channel breakdown are never built.
func Finance(r *web.Request) *web.Response {
	daily, _, guard := dailyFinance(r)
	if guard != nil {
		return guard
	}

	return web.JSON(DailyReportResponse{Daily: daily})
}

// Page renders the lapkeu page with daily-only rows ordered from today to oldest.
func Page(r *web.Request) *web.Response {
	daily, filters, guard := dailyFinance(r)
	if guard != nil {
		return guard
	}

	return inertia.Render("Owner/Lapkeu", inertia.Props{
		"daily":   daily,
		"filters": filters,
	})
}

func dailyFinance(r *web.Request) ([]services.FinanceDaily, PeriodFilters, *web.Response) {
	rows, filters, guard := dailyRows(r)
	if guard != nil {
		return nil, filters, guard
	}

	today := date.Now(r).In(jakarta).Format(time.DateOnly)

	return dailyNewestFirst(rows, today), filters, nil
}

func dailyRows(r *web.Request) ([]services.FinanceDaily, PeriodFilters, *web.Response) {
	tenant := authn.CurrentTenant(r)

	var filters PeriodFilters
	if err := r.QueryInto(&filters); err != nil {
		return nil, filters, web.Fail(err)
	}

	if filters.From == "" && filters.To == "" {
		daily, err := services.DailyFinanceHistory(r, tenant.ID, tenant.PPHFinalPct, 0)
		if err != nil {
			return nil, filters, web.Fail(err)
		}

		return daily, filters, nil
	}

	start, end, err := services.ParseRange(date.Now(r), filters.From, filters.To)
	if errors.Is(err, services.ErrInvalidRange) {
		return nil, filters, web.Invalid("from", "Rentang tanggal tidak valid.")
	}
	if err != nil {
		return nil, filters, web.Fail(err)
	}

	daily, err := services.DailyFinanceRange(r, tenant.ID, tenant.PPHFinalPct, start, end)
	if err != nil {
		return nil, filters, web.Fail(err)
	}

	return daily, filters, nil
}

// dailyNewestFirst copies the daily rows, normalizes each date to YYYY-MM-DD,
// drops days after today, and sorts newest first. The input slice is untouched.
func dailyNewestFirst(rows []services.FinanceDaily, today string) []services.FinanceDaily {
	out := make([]services.FinanceDaily, 0, len(rows))
	for _, row := range rows {
		day := dateOnly(row.Date)
		if day == "" {
			continue
		}
		if today != "" && day > today {
			continue
		}
		row.Date = day
		out = append(out, row)
	}

	// ISO-8601 (YYYY-MM-DD) aman dibandingkan secara leksikografis.
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Date > out[j].Date
	})

	return out
}

// dateOnly turns a date or a timestamp into YYYY-MM-DD. Timestamps are read as
// UTC and dated in Jakarta, so an evening UTC order lands on the next WIB day.
func dateOnly(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	if _, err := time.Parse(time.DateOnly, trimmed); err == nil {
		return trimmed
	}

	for _, layout := range timestampLayouts {
		parsed, err := time.Parse(layout, trimmed)
		if err != nil {
			continue
		}

		return parsed.In(jakarta).Format(time.DateOnly)
	}

	return ""
}
