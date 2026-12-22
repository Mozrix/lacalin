// Package reports builds the profit and loss view (lapkeu) with commission
// breakdown per channel.
package reports

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/services"
)

// PeriodFilters is the date range a lapkeu request asks about.
type PeriodFilters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Finance returns the profit and loss summary, per-channel breakdown, and daily
// series for a date range (default: the last 30 days).
func Finance(r *web.Request) *web.Response {
	report, _, guard := financeReport(r)
	if guard != nil {
		return guard
	}

	return web.JSON(report)
}

// Page renders the lapkeu page for the requested range.
func Page(r *web.Request) *web.Response {
	report, filters, guard := financeReport(r)
	if guard != nil {
		return guard
	}

	return inertia.Render("Owner/Lapkeu", inertia.Props{
		"finance": report,
		"filters": filters,
	})
}

func financeReport(r *web.Request) (services.FinanceReport, PeriodFilters, *web.Response) {
	tenant := authn.CurrentTenant(r)

	var filters PeriodFilters
	if err := r.QueryInto(&filters); err != nil {
		return services.FinanceReport{}, filters, web.Fail(err)
	}

	start, end, err := services.ParseRange(date.Now(r), filters.From, filters.To)
	if errors.Is(err, services.ErrInvalidRange) {
		return services.FinanceReport{}, filters, web.Invalid("from", "Rentang tanggal tidak valid.")
	}
	if err != nil {
		return services.FinanceReport{}, filters, web.Fail(err)
	}

	report, err := services.BuildFinanceReport(r, tenant.ID, tenant.PPHFinalPct, start, end)
	if err != nil {
		return services.FinanceReport{}, filters, web.Fail(err)
	}

	return report, filters, nil
}
