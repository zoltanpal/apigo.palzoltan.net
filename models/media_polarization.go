package models

type PolarizationSource struct {
	SourceID     int     `json:"source_id"`
	Source       string  `json:"source"`
	Total        int     `json:"total"`
	Positive     int     `json:"positive"`
	Neutral      int     `json:"neutral"`
	Negative     int     `json:"negative"`
	NetSentiment float64 `json:"net_sentiment"`
	Eligible     bool    `json:"eligible"`
}

type PolarizationExtreme struct {
	Source string  `json:"source"`
	Score  float64 `json:"score"`
}

type PolarizationSummary struct {
	TotalMentions   int                  `json:"total_mentions"`
	TotalSources    int                  `json:"total_sources"`
	EligibleSources int                  `json:"eligible_sources"`
	MinimumMentions int                  `json:"minimum_mentions"`
	Index           *float64             `json:"polarization_index"`
	PreviousIndex   *float64             `json:"previous_polarization_index"`
	Change          *float64             `json:"polarization_change"`
	MostPositive    *PolarizationExtreme `json:"most_positive"`
	MostNegative    *PolarizationExtreme `json:"most_negative"`
}

type PolarizationPeriod struct {
	Period  string               `json:"period"`
	Index   *float64             `json:"polarization_index"`
	Sources []PolarizationSource `json:"sources"`
}

type PolarizationReport struct {
	Summary  PolarizationSummary  `json:"summary"`
	Sources  []PolarizationSource `json:"sources"`
	Timeline []PolarizationPeriod `json:"timeline"`
}
