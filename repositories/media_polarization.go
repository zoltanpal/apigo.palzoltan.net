package repositories

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/lib/pq"
	"golang-restapi/db"
	"golang-restapi/models"
	"golang-restapi/queries"
)

const minimumMentions = 10
const polarizationDate = "2006-01-02"

type sourceTotals struct {
	models.PolarizationSource
	signedSum float64
}

type polarizationBucket map[int]sourceTotals

func (b polarizationBucket) add(row sourceTotals) {
	s := b[row.SourceID]
	s.SourceID, s.Source = row.SourceID, row.Source
	s.Positive += row.Positive
	s.Negative += row.Negative
	s.Neutral += row.Neutral
	s.Total = s.Positive + s.Negative + s.Neutral
	s.signedSum += row.signedSum
	b[row.SourceID] = s
}

func (b polarizationBucket) scores() []models.PolarizationSource {
	out := make([]models.PolarizationSource, 0, len(b))
	for _, s := range b {
		s.NetSentiment = s.signedSum / float64(s.Total)
		s.Eligible = s.Total >= minimumMentions
		out = append(out, s.PolarizationSource)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].NetSentiment == out[j].NetSentiment {
			return out[i].SourceID < out[j].SourceID
		}
		return out[i].NetSentiment > out[j].NetSentiment
	})
	return out
}

// Each pair has equal weight. The maximum possible pairwise gap is 2.
func polarizationIndex(sources []models.PolarizationSource) *float64 {
	var sum float64
	pairs := 0
	for i, a := range sources {
		if !a.Eligible {
			continue
		}
		for _, b := range sources[:i] {
			if b.Eligible {
				sum += math.Abs(a.NetSentiment - b.NetSentiment)
				pairs++
			}
		}
	}
	if pairs == 0 {
		return nil
	}
	index := 50 * sum / float64(pairs)
	return &index
}

func polarizationSummary(current, previous []models.PolarizationSource) models.PolarizationSummary {
	s := models.PolarizationSummary{MinimumMentions: minimumMentions, TotalSources: len(current), Index: polarizationIndex(current), PreviousIndex: polarizationIndex(previous)}
	// Do not attribute a change in participating publishers to a change in tone.
	cohort := map[int]bool{}
	for _, p := range previous {
		if p.Eligible {
			cohort[p.SourceID] = true
		}
	}
	same := true
	for _, p := range current {
		s.TotalMentions += p.Total
		if !p.Eligible {
			continue
		}
		if !cohort[p.SourceID] {
			same = false
		}
		s.EligibleSources++
		extreme := &models.PolarizationExtreme{Source: p.Source, Score: p.NetSentiment}
		if s.MostPositive == nil {
			s.MostPositive = extreme
		}
		s.MostNegative = extreme
	}
	if s.EligibleSources < 2 {
		s.MostPositive = nil
		s.MostNegative = nil
	}
	if same && len(cohort) == s.EligibleSources && s.Index != nil && s.PreviousIndex != nil {
		change := *s.Index - *s.PreviousIndex
		s.Change = &change
	}
	return s
}

// Use calendar boundaries matching PostgreSQL date_trunc, including Monday weeks.
func polarizationTimeline(start, end time.Time, group string, buckets map[string]polarizationBucket) []models.PolarizationPeriod {
	year, month, _ := start.Date()
	cursor := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	months, days := 1, 0
	switch group {
	case "week":
		cursor = start.AddDate(0, 0, -(int(start.Weekday())+6)%7)
		months, days = 0, 7
	case "quarter":
		cursor = cursor.AddDate(0, -(int(month)-1)%3, 0)
		months = 3
	case "year":
		cursor = cursor.AddDate(0, 1-int(month), 0)
		months = 12
	}
	out := []models.PolarizationPeriod{}
	for ; !cursor.After(end); cursor = cursor.AddDate(0, months, days) {
		key := cursor.Format(polarizationDate)
		sources := buckets[key].scores()
		out = append(out, models.PolarizationPeriod{Period: key, Sources: sources, Index: polarizationIndex(sources)})
	}
	return out
}

func MediaPolarization(ctx context.Context, start, end time.Time, word, group string, ids []int64) (models.PolarizationReport, error) {
	var report models.PolarizationReport
	days := int((end.Unix()-start.Unix())/86400) + 1
	previousStart := start.AddDate(0, 0, -days)
	rows, err := db.DB.QueryContext(ctx, queries.MediaPolarization, previousStart.Format(polarizationDate), start.Format(polarizationDate), end.Format(polarizationDate), word, group, pq.Array(ids))
	if err != nil {
		return report, fmt.Errorf("query media polarization: %w", err)
	}
	defer rows.Close()
	current, previous := polarizationBucket{}, polarizationBucket{}
	buckets := map[string]polarizationBucket{}
	for rows.Next() {
		var prior bool
		var key string
		var row sourceTotals
		if err := rows.Scan(&prior, &key, &row.SourceID, &row.Source, &row.Positive, &row.Neutral, &row.Negative, &row.signedSum); err != nil {
			return report, fmt.Errorf("scan media polarization: %w", err)
		}
		if prior {
			previous.add(row)
			continue
		}
		current.add(row)
		if buckets[key] == nil {
			buckets[key] = polarizationBucket{}
		}
		buckets[key].add(row)
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	report.Sources = current.scores()
	report.Summary = polarizationSummary(report.Sources, previous.scores())
	report.Timeline = polarizationTimeline(start, end, group, buckets)
	return report, nil
}
