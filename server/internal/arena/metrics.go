package arena

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
)

var errUnknownLadder = errors.New("arena: a journal names a ladder that does not exist")

type metrics struct {
	answered       prometheus.Histogram
	finishing      prometheus.Histogram
	waited         *prometheus.HistogramVec
	finished       *prometheus.CounterVec
	eliminations   *prometheus.CounterVec
	penalties      *prometheus.CounterVec
	refused        *prometheus.CounterVec
	missedChecks   prometheus.Counter
	holds          prometheus.Counter
	journalErrors  prometheus.Counter
	readersDropped prometheus.Counter
}

func newMetrics(r prometheus.Registerer, a *Arena) *metrics {
	counter := func(name, help string) prometheus.Counter {
		return prometheus.NewCounter(prometheus.CounterOpts{Name: name, Help: help})
	}
	counters := func(name, help string, labels ...string) *prometheus.CounterVec {
		return prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)
	}
	m := &metrics{
		answered: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name: "gemgate_answer_seconds", Help: "From reading a move to having written the next request.",
			Buckets: []float64{.00005, .0001, .00025, .0005, .001, .0025, .005, .01, .02, .05, .1, .5},
		}),
		finishing: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name: "gemgate_finish_seconds", Help: "From the end of a game to its stored result.",
			Buckets: []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 5, 30},
		}),
		waited: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "gemgate_queue_seconds", Help: "How long general bots waited for a ranked game.",
			Buckets: []float64{1, 2, 5, 10, 15, 20, 25, 30, 45, 60, 120, 300},
		}, []string{"ladder"}),
		finished:       counters("gemgate_games_finished_total", "Stored results.", "ladder", "mode"),
		eliminations:   counters("gemgate_eliminations_total", "Seats removed from games.", "mode", "reason"),
		penalties:      counters("gemgate_penalties_total", "Automatic penalties.", "kind"),
		refused:        counters("gemgate_refused_total", "Connections and queue requests refused.", "reason"),
		missedChecks:   counter("gemgate_ready_checks_missed_total", "Ready checks left unanswered."),
		holds:          counter("gemgate_holds_total", "Times the clocks were held because most connections broke."),
		journalErrors:  counter("gemgate_journal_errors_total", "Games whose journal could not be written."),
		readersDropped: counter("gemgate_feed_dropped_total", "Readers of the public feed cut off for falling behind."),
	}
	r.MustRegister(m.answered, m.finishing, m.waited, m.finished, m.eliminations, m.penalties, m.refused, m.missedChecks, m.holds, m.journalErrors, m.readersDropped,
		gauge("gemgate_connections", "Connected bots.", func() float64 { return float64(a.links) }, a),
		gauge("gemgate_connections_house", "Connected house bots.", func() float64 {
			n := 0
			for _, b := range a.bots {
				if b.house && b.link != nil {
					n++
				}
			}
			return float64(n)
		}, a),
		gauge("gemgate_games", "Games in progress.", func() float64 { return float64(len(a.games)) }, a),
	)
	return m
}

func gauge(name, help string, read func() float64, a *Arena) prometheus.Collector {
	return prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: name, Help: help}, func() float64 {
		a.mu.Lock()
		defer a.mu.Unlock()
		return read()
	})
}
