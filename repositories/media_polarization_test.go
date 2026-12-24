package repositories

import (
	"testing"
	"time"

	"golang-restapi/models"
)

func TestPolarizationWeightedScore(t *testing.T) {
	b := polarizationBucket{}
	b.add(sourceTotals{models.PolarizationSource{SourceID: 1, Positive: 15}, 12})
	b.add(sourceTotals{models.PolarizationSource{SourceID: 1, Negative: 5}, -2})
	b.add(sourceTotals{models.PolarizationSource{SourceID: 2, Negative: 10}, -5})
	b.add(sourceTotals{models.PolarizationSource{SourceID: 3, Positive: 9}, 9})
	current := b.scores()
	if current[0].Eligible || current[1].NetSentiment != 0.5 {
		t.Fatal(current)
	}
	s := polarizationSummary(current, current)
	if s.Index == nil || *s.Index != 50 || s.TotalMentions != 39 || s.EligibleSources != 2 || s.Change == nil || *s.Change != 0 {
		t.Fatal(s)
	}
	current[1].SourceID = 4
	if polarizationSummary(current, b.scores()).Change != nil {
		t.Fatal("different publisher sets")
	}
	if polarizationIndex(current[:2]) != nil {
		t.Fatal("only one eligible publisher")
	}
}

func TestPolarizationCalendar(t *testing.T) {
	start := time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 4)
	for group, expected := range map[string]string{"week": "2024-02-26", "month": "2024-02-01", "quarter": "2024-01-01", "year": "2024-01-01"} {
		points := polarizationTimeline(start, end, group, nil)
		if points[0].Period != expected || points[0].Index != nil || points[0].Sources == nil {
			t.Fatal(group, points)
		}
		if (group == "week" || group == "month") && len(points) != 2 {
			t.Fatal(group, points)
		}
	}
}
