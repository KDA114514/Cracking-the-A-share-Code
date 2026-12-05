package local

import (
	"math"
	"sort"
	"strings"
)

type XrxdEvent struct {
	Date        string
	Fenhong     float64
	Peigujia    float64
	Songzhuangu float64
	Peigu       float64
}

func (e XrxdEvent) mc() (m, c float64) {
	m = (10 + e.Songzhuangu + e.Peigu) / 10
	c = (e.Fenhong - e.Peigu*e.Peigujia) / 10
	if m == 0 {
		m = 1
	}
	return
}

func ApplyQFQEvents(records []DayRecord, events []XrxdEvent) []DayRecord {
	if len(records) == 0 || len(events) == 0 {
		return records
	}

	type ev struct {
		dateCompact string
		m, c        float64
	}
	evs := make([]ev, 0, len(events))
	for _, e := range events {
		m, c := e.mc()
		evs = append(evs, ev{dateCompact: e.Date, m: m, c: c})
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].dateCompact < evs[j].dateCompact })

	latest := compactDate(records[len(records)-1].Date)
	drop := 0
	for drop < len(evs) && evs[drop].dateCompact > latest {
		drop++
	}
	evs = evs[drop:]
	if len(evs) == 0 {
		return records
	}

	out := make([]DayRecord, len(records))
	a, b := 1.0, 0.0
	ei := len(evs) - 1
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		cur := compactDate(rec.Date)
		for ei >= 0 && evs[ei].dateCompact > cur {
			em, ec := evs[ei].m, evs[ei].c
			a = a / em
			b = b - a*ec
			ei--
		}
		out[i] = DayRecord{
			Date:   rec.Date,
			Open:   roundHalfUp2(a*rec.Open + b),
			High:   roundHalfUp2(a*rec.High + b),
			Low:    roundHalfUp2(a*rec.Low + b),
			Close:  roundHalfUp2(a*rec.Close + b),
			Volume: rec.Volume,
			Amount: rec.Amount,
		}
	}
	return out
}

func roundHalfUp2(v float64) float64 {
	return math.Round(v*100) / 100
}

func ApplyQFQProportional(records []DayRecord, events []XrxdEvent) []DayRecord {
	if len(records) == 0 || len(events) == 0 {
		return records
	}

	type ev struct {
		dateCompact string
		m, c        float64
	}
	evs := make([]ev, 0, len(events))
	for _, e := range events {
		m, c := e.mc()
		evs = append(evs, ev{dateCompact: e.Date, m: m, c: c})
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].dateCompact < evs[j].dateCompact })

	latest := compactDate(records[len(records)-1].Date)
	drop := 0
	for drop < len(evs) && evs[drop].dateCompact > latest {
		drop++
	}
	evs = evs[drop:]
	if len(evs) == 0 {
		return records
	}

	out := make([]DayRecord, len(records))
	factor := 1.0
	ei := len(evs) - 1
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		cur := compactDate(rec.Date)
		for ei >= 0 && evs[ei].dateCompact > cur {
			m, c := evs[ei].m, evs[ei].c
			prev := rec.Close
			var ratio float64
			if prev > 0 && prev > c {
				ratio = (prev - c) / (prev * m)
			} else {
				ratio = 1 / m
			}
			factor *= ratio
			ei--
		}
		out[i] = DayRecord{
			Date:   rec.Date,
			Open:   rec.Open * factor,
			High:   rec.High * factor,
			Low:    rec.Low * factor,
			Close:  rec.Close * factor,
			Volume: rec.Volume,
			Amount: rec.Amount,
		}
	}
	return out
}

func compactDate(d string) string {
	if len(d) == 10 && strings.Contains(d, "-") {
		return d[:4] + d[5:7] + d[8:10]
	}
	return d
}
