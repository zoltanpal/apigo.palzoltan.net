package queries

// Keep the two windows separate even when they share a calendar bucket.
// The signed sum lets Go weight the full range by headlines, not by periods.
const MediaPolarization = `
SELECT f.feed_date < $2::date AS previous,
       to_char(date_trunc($5::text, f.feed_date::timestamp), 'YYYY-MM-DD') AS period,
       s.id, s.name,
       count(*) FILTER (WHERE fs.sentiment_key = 'positive'),
       count(*) FILTER (WHERE fs.sentiment_key = 'neutral'),
       count(*) FILTER (WHERE fs.sentiment_key = 'negative'),
       coalesce(sum(CASE fs.sentiment_key
           WHEN 'positive' THEN fs.sentiment_value
           WHEN 'negative' THEN -fs.sentiment_value
           ELSE 0 END), 0)::double precision
FROM feeds f
JOIN feed_sentiments fs ON fs.feed_id = f.id AND fs.feed_date = f.feed_date AND fs.model_id = 1
JOIN sources s ON s.id = f.source_id
WHERE f.feed_date BETWEEN $1::date AND $3::date
  AND fs.feed_date BETWEEN $1::date AND $3::date
  AND f.search_vector @@ to_tsquery('public.hun_unaccent', $4::text || ':*')
  AND ($6::int[] IS NULL OR f.source_id = ANY($6::int[]))
  AND fs.sentiment_key IN ('positive','neutral','negative')
GROUP BY 1, 2, s.id, s.name
ORDER BY 1, 2, s.id`
