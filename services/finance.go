package services

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// ErrInvalidRange marks a from/to pair that is not a usable date range.
var ErrInvalidRange = errors.New("rentang tanggal tidak valid")

// FinanceSummary is the whole-period profit and loss headline.
type FinanceSummary struct {
	OrderCount   int             `json:"order_count"`
	GrossSales   numeric.Decimal `json:"gross_sales"`
	NetPayout    numeric.Decimal `json:"net_payout"`
	Commission   numeric.Decimal `json:"platform_commission"`
	PromoSubsidy numeric.Decimal `json:"promo_subsidy"`
	COGS         numeric.Decimal `json:"cogs"`
	PPHFinal     numeric.Decimal `json:"pph_final"`
	NetProfit    numeric.Decimal `json:"net_profit"`
}

// FinanceChannel is one selling channel's contribution to the period.
type FinanceChannel struct {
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

// FinanceDaily is one day of the period's series.
type FinanceDaily struct {
	Date      string          `json:"date"`
	Gross     numeric.Decimal `json:"gross_sales"`
	Net       numeric.Decimal `json:"net_payout"`
	COGS      numeric.Decimal `json:"cogs"`
	NetProfit numeric.Decimal `json:"net_profit"`
}

// FinanceReport is the lapkeu view: headline, per channel, and daily.
type FinanceReport struct {
	From     string           `json:"from"`
	To       string           `json:"to"`
	Summary  FinanceSummary   `json:"summary"`
	Channels []FinanceChannel `json:"channels"`
	Daily    []FinanceDaily   `json:"daily"`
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

// ParseRange turns an inclusive from/to date pair into the half-open
// [start, end) window the report queries use, defaulting to the last 30 days.
func ParseRange(now time.Time, from, to string) (time.Time, time.Time, error) {
	now = now.UTC()
	start := date.StartOfDay(now).AddDate(0, 0, -29)
	end := date.StartOfDay(now).AddDate(0, 0, 1)

	if from != "" {
		parsed, err := time.Parse("2006-01-02", from)
		if err != nil {
			return time.Time{}, time.Time{}, ErrInvalidRange
		}
		start = parsed.UTC()
	}
	if to != "" {
		parsed, err := time.Parse("2006-01-02", to)
		if err != nil {
			return time.Time{}, time.Time{}, ErrInvalidRange
		}
		end = parsed.UTC().AddDate(0, 0, 1)
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, ErrInvalidRange
	}

	return start, end, nil
}

// BuildFinanceReport builds the profit and loss view for the window [start, end).
func BuildFinanceReport(ctx context.Context, tenantID uuid.UUID, pphFinalPct numeric.Decimal, start, end time.Time) (FinanceReport, error) {
	headline, err := db.SelectOne[FinanceSummary](ctx, orderTotalsQuery, tenantID, start, end)
	if err != nil {
		return FinanceReport{}, fmt.Errorf("finance report: totals: %w", err)
	}

	cogs, err := db.SelectOne[numeric.Decimal](ctx, cogsQuery, tenantID, start, end)
	if err != nil {
		return FinanceReport{}, fmt.Errorf("finance report: cogs: %w", err)
	}

	headline.COGS = cogs
	headline.PPHFinal = percent(headline.NetPayout, pphFinalPct)
	headline.NetProfit = headline.NetPayout.Sub(headline.COGS).Sub(headline.PPHFinal)

	channels, err := channelBreakdown(ctx, tenantID, start, end, pphFinalPct)
	if err != nil {
		return FinanceReport{}, err
	}

	daily, err := dailySeries(ctx, tenantID, start, end, pphFinalPct)
	if err != nil {
		return FinanceReport{}, err
	}

	return FinanceReport{
		From:     start.Format("2006-01-02"),
		To:       end.AddDate(0, 0, -1).Format("2006-01-02"),
		Summary:  headline,
		Channels: channels,
		Daily:    daily,
	}, nil
}

// DailyFinanceRange returns the daily series for the half-open window
// [start, end), oldest day first, without building the summary or channels.
func DailyFinanceRange(ctx context.Context, tenantID uuid.UUID, pphFinalPct numeric.Decimal, start, end time.Time) ([]FinanceDaily, error) {
	return dailySeries(ctx, tenantID, start, end, pphFinalPct)
}

// dailyHistoryLimit bounds how many days of history one tenant may read, so the
// unbounded lapkeu query never walks the whole orders table.
const dailyHistoryLimit = 366

// DailyFinanceHistory returns the tenant's daily series for its whole order
// history, newest day first, sidestepping the 30 day default ParseRange applies.
// A limit of 0 or anything above dailyHistoryLimit is clamped to the bound.
func DailyFinanceHistory(ctx context.Context, tenantID uuid.UUID, pphFinalPct numeric.Decimal, limit int) ([]FinanceDaily, error) {
	if limit <= 0 || limit > dailyHistoryLimit {
		limit = dailyHistoryLimit
	}

	type dailyRow struct {
		Day        string          `db:"day" json:"day"`
		GrossSales numeric.Decimal `db:"gross_sales" json:"gross_sales"`
		NetPayout  numeric.Decimal `db:"net_payout" json:"net_payout"`
		COGS       numeric.Decimal `db:"cogs" json:"cogs"`
	}

	rows, err := db.Select[dailyRow](ctx, `select to_char(date_trunc('day', o.ordered_at), 'YYYY-MM-DD') as day,
       coalesce(sum(o.gross_amount), 0) as gross_sales,
       coalesce(sum(o.net_payout), 0) as net_payout,
       coalesce(sum(coalesce(items.cogs, 0)), 0) as cogs
from orders o
left join (select order_id, sum(unit_hpp_snapshot * quantity) as cogs
       from order_items
       group by order_id) items on items.order_id = o.id
where o.tenant_id = ? and o.status = 'COMPLETED'
group by day
order by day desc
limit ?`, tenantID, limit)
	if err != nil {
		return nil, fmt.Errorf("finance report: daily history: %w", err)
	}

	daily := make([]FinanceDaily, 0, len(rows))
	for _, row := range rows {
		pph := percent(row.NetPayout, pphFinalPct)
		daily = append(daily, FinanceDaily{
			Date:      row.Day,
			Gross:     row.GrossSales,
			Net:       row.NetPayout,
			COGS:      row.COGS,
			NetProfit: row.NetPayout.Sub(row.COGS).Sub(pph),
		})
	}

	return daily, nil
}

func channelBreakdown(ctx context.Context, tenantID uuid.UUID, start, end time.Time, pphPct numeric.Decimal) ([]FinanceChannel, error) {
	type orderRow struct {
		Channel            models.Channel  `db:"channel" json:"channel"`
		Orders             int             `db:"orders" json:"orders"`
		GrossSales         numeric.Decimal `db:"gross_sales" json:"gross_sales"`
		NetPayout          numeric.Decimal `db:"net_payout" json:"net_payout"`
		PlatformCommission numeric.Decimal `db:"platform_commission" json:"platform_commission"`
		PromoSubsidy       numeric.Decimal `db:"promo_subsidy" json:"promo_subsidy"`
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
		return nil, fmt.Errorf("finance report: channels: %w", err)
	}

	type cogsRow struct {
		Channel models.Channel  `db:"channel" json:"channel"`
		COGS    numeric.Decimal `db:"cogs" json:"cogs"`
	}
	cogsRows, err := db.Select[cogsRow](ctx, `select o.channel, coalesce(sum(oi.unit_hpp_snapshot * oi.quantity), 0) as cogs
from order_items oi
join orders o on o.id = oi.order_id
where o.tenant_id = ? and o.status = 'COMPLETED' and o.ordered_at >= ? and o.ordered_at < ?
group by o.channel`, tenantID, start, end)
	if err != nil {
		return nil, fmt.Errorf("finance report: channel cogs: %w", err)
	}

	cogsByChannel := map[models.Channel]numeric.Decimal{}
	for _, row := range cogsRows {
		cogsByChannel[row.Channel] = row.COGS
	}

	rows := make([]FinanceChannel, 0, len(orders))
	for _, row := range orders {
		cogs := cogsByChannel[row.Channel]
		pph := percent(row.NetPayout, pphPct)
		rows = append(rows, FinanceChannel{
			Channel:    row.Channel,
			Orders:     row.Orders,
			Gross:      row.GrossSales,
			Net:        row.NetPayout,
			Commission: row.PlatformCommission,
			Subsidy:    row.PromoSubsidy,
			COGS:       cogs,
			PPHFinal:   pph,
			NetProfit:  row.NetPayout.Sub(cogs).Sub(pph),
		})
	}

	return rows, nil
}

func dailySeries(ctx context.Context, tenantID uuid.UUID, start, end time.Time, pphPct numeric.Decimal) ([]FinanceDaily, error) {
	type orderRow struct {
		Day        string          `db:"day" json:"day"`
		GrossSales numeric.Decimal `db:"gross_sales" json:"gross_sales"`
		NetPayout  numeric.Decimal `db:"net_payout" json:"net_payout"`
	}

	orders, err := db.Select[orderRow](ctx, `select to_char(date_trunc('day', ordered_at), 'YYYY-MM-DD') as day,
       coalesce(sum(gross_amount), 0) as gross_sales,
       coalesce(sum(net_payout), 0) as net_payout
from orders
where tenant_id = ? and status = 'COMPLETED' and ordered_at >= ? and ordered_at < ?
group by day
order by day`, tenantID, start, end)
	if err != nil {
		return nil, fmt.Errorf("finance report: daily totals: %w", err)
	}

	type cogsRow struct {
		Day  string          `db:"day" json:"day"`
		COGS numeric.Decimal `db:"cogs" json:"cogs"`
	}
	cogsRows, err := db.Select[cogsRow](ctx, `select to_char(date_trunc('day', o.ordered_at), 'YYYY-MM-DD') as day,
       coalesce(sum(oi.unit_hpp_snapshot * oi.quantity), 0) as cogs
from order_items oi
join orders o on o.id = oi.order_id
where o.tenant_id = ? and o.status = 'COMPLETED' and o.ordered_at >= ? and o.ordered_at < ?
group by day`, tenantID, start, end)
	if err != nil {
		return nil, fmt.Errorf("finance report: daily cogs: %w", err)
	}

	ordersByDay := map[string]orderRow{}
	for _, row := range orders {
		ordersByDay[row.Day] = row
	}

	cogsByDay := map[string]numeric.Decimal{}
	for _, row := range cogsRows {
		cogsByDay[row.Day] = row.COGS
	}

	zero := numeric.FromInt(0)
	rows := make([]FinanceDaily, 0, len(orders))
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		gross, net, cogs := zero, zero, zero
		if row, ok := ordersByDay[key]; ok {
			gross, net = row.GrossSales, row.NetPayout
		}
		if value, ok := cogsByDay[key]; ok {
			cogs = value
		}
		pph := percent(net, pphPct)
		rows = append(rows, FinanceDaily{
			Date:      key,
			Gross:     gross,
			Net:       net,
			COGS:      cogs,
			NetProfit: net.Sub(cogs).Sub(pph),
		})
	}

	return rows, nil
}

func percent(amount, pct numeric.Decimal) numeric.Decimal {
	return amount.Mul(pct).Div(numeric.FromInt(100), 2)
}
