// Package reports builds the profit and loss view (lapkeu) with commission
// breakdown per channel.
package reports

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/models"
)

type summary struct {
	OrderCount   int             `json:"order_count"`
	GrossSales   numeric.Decimal `json:"gross_sales"`
	NetPayout    numeric.Decimal `json:"net_payout"`
	Commission   numeric.Decimal `json:"platform_commission"`
	PromoSubsidy numeric.Decimal `json:"promo_subsidy"`
	COGS         numeric.Decimal `json:"cogs"`
	PPHFinal     numeric.Decimal `json:"pph_final"`
	NetProfit    numeric.Decimal `json:"net_profit"`
}

type channelRow struct {
	Channel    models.Channel  `json:"channel"`
	Orders     int             `json:"orders"`
	Gross      numeric.Decimal `json:"gross_sales"`
	Net        numeric.Decimal `json:"net_payout"`
	Commission numeric.Decimal `json:"platform_commission"`
	Subsidy    numeric.Decimal `json:"promo_subsidy"`
	COGS       numeric.Decimal `json:"cogs"`
	PPHFinal   numeric.Decimal `json:"pph_final"`
	NetProfit  numeric.Decimal `json:"net_profit"`
}

type dailyRow struct {
	Date      string          `json:"date"`
	Gross     numeric.Decimal `json:"gross_sales"`
	Net       numeric.Decimal `json:"net_payout"`
	COGS      numeric.Decimal `json:"cogs"`
	NetProfit numeric.Decimal `json:"net_profit"`
}

const orderTotalsQuery = `select count(*) as order_count,
       coalesce(sum(gross_amount), 0) as gross_sales,
       coalesce(sum(net_payout), 0) as net_payout,
       coalesce(sum(platform_commission), 0) as platform_commission,
       coalesce(sum(promo_subsidy), 0) as promo_subsidy
from orders
where tenant_id = ? and status = 'COMPLETED' and ordered_at >= ? and ordered_at < ?`

const cogsQuery = `select coalesce(sum(oi.unit_hpp_snapshot * oi.quantity), 0) as cogs
from order_items oi
join orders o on o.id = oi.order_id
where o.tenant_id = ? and o.status = 'COMPLETED' and o.ordered_at >= ? and o.ordered_at < ?`

// Finance returns the profit and loss summary, per-channel breakdown, and daily
// series for a date range (default: the last 30 days).
func Finance(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	var filters struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	start, end, ok := rangeBounds(r, filters.From, filters.To)
	if !ok {
		return web.Invalid("from", "Rentang tanggal tidak valid.")
	}

	headline, err := db.SelectOne[summary](r, orderTotalsQuery, tenant.ID, start, end)
	if err != nil {
		return web.Fail(err)
	}

	cogs, err := db.SelectOne[numeric.Decimal](r, cogsQuery, tenant.ID, start, end)
	if err != nil {
		return web.Fail(err)
	}

	headline.COGS = cogs
	headline.PPHFinal = percent(headline.NetPayout, tenant.PPHFinalPct)
	headline.NetProfit = headline.NetPayout.Sub(headline.COGS).Sub(headline.PPHFinal)

	channels, err := channelBreakdown(r, tenant.ID, start, end, tenant.PPHFinalPct)
	if err != nil {
		return web.Fail(err)
	}

	daily, err := dailySeries(r, tenant.ID, start, end, tenant.PPHFinalPct)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"from":     start.Format("2006-01-02"),
		"to":       end.AddDate(0, 0, -1).Format("2006-01-02"),
		"summary":  headline,
		"channels": channels,
		"daily":    daily,
	})
}

func channelBreakdown(ctx context.Context, tenantID uuid.UUID, start, end time.Time, pphPct numeric.Decimal) ([]channelRow, error) {
	type orderRow struct {
		Channel    models.Channel  `json:"channel"`
		Orders     int             `json:"orders"`
		Gross      numeric.Decimal `json:"gross_sales"`
		Net        numeric.Decimal `json:"net_payout"`
		Commission numeric.Decimal `json:"platform_commission"`
		Subsidy    numeric.Decimal `json:"promo_subsidy"`
	}

	orders, err := db.Select[orderRow](ctx, `select channel, count(*) as orders,
	       coalesce(sum(gross_amount), 0) as gross_sales,
	       coalesce(sum(net_payout), 0) as net_payout,
	       coalesce(sum(platform_commission), 0) as platform_commission,
	       coalesce(sum(promo_subsidy), 0) as promo_subsidy
	from orders
	where tenant_id = ? and status = 'COMPLETED' and ordered_at >= ? and ordered_at < ?
	group by channel
	order by channel`, tenantID, start, end)
	if err != nil {
		return nil, err
	}

	type cogsRow struct {
		Channel models.Channel  `json:"channel"`
		COGS    numeric.Decimal `json:"cogs"`
	}
	cogsRows, err := db.Select[cogsRow](ctx, `select o.channel, coalesce(sum(oi.unit_hpp_snapshot * oi.quantity), 0) as cogs
	from order_items oi
	join orders o on o.id = oi.order_id
	where o.tenant_id = ? and o.status = 'COMPLETED' and o.ordered_at >= ? and o.ordered_at < ?
	group by o.channel`, tenantID, start, end)
	if err != nil {
		return nil, err
	}

	cogsByChannel := map[models.Channel]numeric.Decimal{}
	for _, row := range cogsRows {
		cogsByChannel[row.Channel] = row.COGS
	}

	rows := make([]channelRow, 0, len(orders))
	for _, row := range orders {
		cogs := cogsByChannel[row.Channel]
		pph := percent(row.Net, pphPct)
		rows = append(rows, channelRow{
			Channel:    row.Channel,
			Orders:     row.Orders,
			Gross:      row.Gross,
			Net:        row.Net,
			Commission: row.Commission,
			Subsidy:    row.Subsidy,
			COGS:       cogs,
			PPHFinal:   pph,
			NetProfit:  row.Net.Sub(cogs).Sub(pph),
		})
	}

	return rows, nil
}

func dailySeries(ctx context.Context, tenantID uuid.UUID, start, end time.Time, pphPct numeric.Decimal) ([]dailyRow, error) {
	type orderRow struct {
		Day   string          `json:"day"`
		Gross numeric.Decimal `json:"gross_sales"`
		Net   numeric.Decimal `json:"net_payout"`
	}

	orders, err := db.Select[orderRow](ctx, `select to_char(date_trunc('day', ordered_at), 'YYYY-MM-DD') as day,
	       coalesce(sum(gross_amount), 0) as gross_sales,
	       coalesce(sum(net_payout), 0) as net_payout
	from orders
	where tenant_id = ? and status = 'COMPLETED' and ordered_at >= ? and ordered_at < ?
	group by day
	order by day`, tenantID, start, end)
	if err != nil {
		return nil, err
	}

	type cogsRow struct {
		Day  string          `json:"day"`
		COGS numeric.Decimal `json:"cogs"`
	}
	cogsRows, err := db.Select[cogsRow](ctx, `select to_char(date_trunc('day', o.ordered_at), 'YYYY-MM-DD') as day,
	       coalesce(sum(oi.unit_hpp_snapshot * oi.quantity), 0) as cogs
	from order_items oi
	join orders o on o.id = oi.order_id
	where o.tenant_id = ? and o.status = 'COMPLETED' and o.ordered_at >= ? and o.ordered_at < ?
	group by day`, tenantID, start, end)
	if err != nil {
		return nil, err
	}

	cogsByDay := map[string]numeric.Decimal{}
	for _, row := range cogsRows {
		cogsByDay[row.Day] = row.COGS
	}

	rows := make([]dailyRow, 0, len(orders))
	for _, row := range orders {
		cogs := cogsByDay[row.Day]
		pph := percent(row.Net, pphPct)
		rows = append(rows, dailyRow{
			Date:      row.Day,
			Gross:     row.Gross,
			Net:       row.Net,
			COGS:      cogs,
			NetProfit: row.Net.Sub(cogs).Sub(pph),
		})
	}

	return rows, nil
}

func percent(amount, pct numeric.Decimal) numeric.Decimal {
	return amount.Mul(pct).Div(numeric.FromInt(100), 2)
}

func rangeBounds(r *web.Request, from, to string) (time.Time, time.Time, bool) {
	now := date.Now(r).UTC()

	start := date.StartOfDay(now).AddDate(0, 0, -29)
	end := date.StartOfDay(now).AddDate(0, 0, 1)

	if from != "" {
		parsed, err := time.Parse("2006-01-02", from)
		if err != nil {
			return time.Time{}, time.Time{}, false
		}
		start = parsed.UTC()
	}
	if to != "" {
		parsed, err := time.Parse("2006-01-02", to)
		if err != nil {
			return time.Time{}, time.Time{}, false
		}
		end = parsed.UTC().AddDate(0, 0, 1)
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, false
	}

	return start, end, true
}
