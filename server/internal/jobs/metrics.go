package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"
)

// backlog reads from the database, whenever the metrics are collected, what an alarm has to know: how
// long ago each periodic job last succeeded, and what waits for how long.
type backlog struct{ w *Worker }

var (
	scheduleAge = prometheus.NewDesc("facetline_schedule_age_seconds", "Time since a periodic job last succeeded.", []string{"name"}, nil)
	waitingJobs = prometheus.NewDesc("facetline_jobs_waiting", "Jobs that are due.", []string{"kind"}, nil)
	unpublished = prometheus.NewDesc("facetline_unpublished_oldest_seconds", "Age of the oldest finished game without published files.", nil, nil)
	walAge      = prometheus.NewDesc("facetline_wal_archive_age_seconds", "Time since the database last archived a segment of its log, or since it started if it never has; 0 if it is not to archive.", nil, nil)
)

// Describe implements prometheus.Collector.
func (backlog) Describe(c chan<- *prometheus.Desc) {
	c <- scheduleAge
	c <- waitingJobs
	c <- unpublished
	c <- walAge
}

// Collect implements prometheus.Collector.
func (b backlog) Collect(c chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	gauges := func(d *prometheus.Desc, sql string) {
		rows, err := b.w.db.Query(ctx, sql)
		if err == nil {
			var name string
			var value float64
			_, err = pgx.ForEachRow(rows, []any{&name, &value}, func() error {
				if name == "" {
					c <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, value)
				} else {
					c <- prometheus.MustNewConstMetric(d, prometheus.GaugeValue, value, name)
				}
				return nil
			})
		}
		if err != nil {
			slog.Warn("backlog not measured", "error", err)
		}
	}
	gauges(scheduleAge, `SELECT name, extract(epoch FROM now() - succeeded_at)::float8 FROM schedules`)
	gauges(waitingJobs, `SELECT kind, count(*)::float8 FROM jobs WHERE run_at <= now() GROUP BY kind`)
	gauges(unpublished, `
		SELECT '', coalesce(max(extract(epoch FROM now() - finished_at)), 0)::float8 FROM games WHERE status = 'finished' AND published_at IS NULL`)
	gauges(walAge, `
		SELECT '', CASE WHEN current_setting('archive_mode') = 'off' THEN 0
			ELSE extract(epoch FROM now() - coalesce(last_archived_time, pg_postmaster_start_time())) END::float8 FROM pg_stat_archiver`)
}
