package repositories

import (
	"context"
	"time"

	"employee-support-portal/database"
)

type DashboardRepository struct{}

type Count struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

type DayCount struct {
	Day      string `json:"day"`
	Created  int    `json:"created"`
	Resolved int    `json:"resolved"`
}

type AssigneeLoad struct {
	UserID   int64  `json:"user_id"`
	Name     string `json:"name"`
	Active   int    `json:"active"`
	Resolved int    `json:"resolved"`
}

// CountBy groups tickets by a whitelisted column. scopeUser (when non-nil) limits to that creator.
func (DashboardRepository) CountBy(ctx context.Context, q database.Querier, column string, scopeUser *int64, since *time.Time) ([]Count, error) {
	switch column {
	case "status", "priority", "category":
	default:
		panic("CountBy: unsupported column " + column)
	}
	rows, err := q.Query(ctx, `SELECT `+column+`, count(*) FROM tickets
		WHERE ($1::bigint IS NULL OR created_by=$1) AND ($2::timestamptz IS NULL OR created_at >= $2)
		GROUP BY 1 ORDER BY 2 DESC`, scopeUser, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Count{}
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Key, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

type AdminTotals struct {
	Total, Unassigned, AssignedToMe, CriticalActive, ResolvedLast7Days, CreatedToday int
	AvgResolutionHours                                                               *float64
	OpenFeedback                                                                     int
}

func (DashboardRepository) AdminTotals(ctx context.Context, q database.Querier, meID int64) (*AdminTotals, error) {
	var t AdminTotals
	err := q.QueryRow(ctx, `SELECT
		count(*),
		count(*) FILTER (WHERE assigned_to IS NULL AND status IN ('OPEN','ASSIGNED','IN_PROGRESS')),
		count(*) FILTER (WHERE assigned_to=$1 AND status IN ('ASSIGNED','IN_PROGRESS')),
		count(*) FILTER (WHERE priority='CRITICAL' AND status IN ('OPEN','ASSIGNED','IN_PROGRESS')),
		count(*) FILTER (WHERE resolved_at >= now() - interval '7 days'),
		count(*) FILTER (WHERE created_at >= date_trunc('day', now())),
		(avg(extract(epoch FROM (resolved_at - created_at))/3600) FILTER (WHERE resolved_at IS NOT NULL))::float8
		FROM tickets`, meID).Scan(&t.Total, &t.Unassigned, &t.AssignedToMe, &t.CriticalActive, &t.ResolvedLast7Days, &t.CreatedToday, &t.AvgResolutionHours)
	if err != nil {
		return nil, err
	}
	err = q.QueryRow(ctx, `SELECT count(*) FROM feedback WHERE status='NEW'`).Scan(&t.OpenFeedback)
	return &t, err
}

func (DashboardRepository) Daily(ctx context.Context, q database.Querier, days int) ([]DayCount, error) {
	rows, err := q.Query(ctx, `
		WITH d AS (SELECT generate_series(current_date - ($1::int - 1), current_date, interval '1 day')::date AS day)
		SELECT to_char(d.day,'YYYY-MM-DD'),
		  (SELECT count(*) FROM tickets t WHERE t.created_at::date = d.day),
		  (SELECT count(*) FROM tickets t WHERE t.resolved_at::date = d.day)
		FROM d ORDER BY d.day`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DayCount{}
	for rows.Next() {
		var c DayCount
		if err := rows.Scan(&c.Day, &c.Created, &c.Resolved); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (DashboardRepository) Workload(ctx context.Context, q database.Querier) ([]AssigneeLoad, error) {
	rows, err := q.Query(ctx, `SELECT u.id, u.name,
		count(t.id) FILTER (WHERE t.status IN ('ASSIGNED','IN_PROGRESS')),
		count(t.id) FILTER (WHERE t.status IN ('RESOLVED','CLOSED'))
		FROM users u LEFT JOIN tickets t ON t.assigned_to=u.id
		WHERE u.role IN ('SUPPORT','ADMIN') AND u.is_active
		GROUP BY u.id, u.name ORDER BY 3 DESC, u.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AssigneeLoad{}
	for rows.Next() {
		var a AssigneeLoad
		if err := rows.Scan(&a.UserID, &a.Name, &a.Active, &a.Resolved); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (DashboardRepository) FeedbackCount(ctx context.Context, q database.Querier, userID int64) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT count(*) FROM feedback WHERE created_by=$1`, userID).Scan(&n)
	return n, err
}
