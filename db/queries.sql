-- name: InsertArticle :exec
INSERT INTO news_articles (
  id, title, description, url, publication_date,
  source_name, category, relevance_score, latitude, longitude, llm_summary
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: UpdateSummary :exec
UPDATE news_articles SET llm_summary = $2 WHERE id = $1;

-- name: GetByCategory :many
SELECT *
FROM news_articles
WHERE category && string_to_array($1, ',')  -- overlap operator
ORDER BY publication_date DESC
LIMIT $2;

-- name: GetBySource :many
SELECT * FROM news_articles WHERE source_name = $1 ORDER BY publication_date DESC LIMIT $2;

-- name: GetByScore :many
SELECT * FROM news_articles WHERE relevance_score >= $1 ORDER BY relevance_score DESC LIMIT $2;

-- name: SearchArticles :many
SELECT * FROM news_articles
WHERE to_tsvector('english', title || ' ' || description)
      @@ plainto_tsquery('english', $1)
ORDER BY relevance_score DESC LIMIT $2;

-- name: NearbyWithinRadius :many
SELECT *
FROM news_articles
WHERE 6371 * 2 * ASIN(
    SQRT(
        POWER(SIN(RADIANS(($1 - latitude)) / 2), 2) +
        COS(RADIANS(latitude)) * COS(RADIANS($1)) *
        POWER(SIN(RADIANS(($2 - longitude)) / 2), 2)
    )
) <= $3
ORDER BY 6371 * 2 * ASIN(
    SQRT(
        POWER(SIN(RADIANS(($1 - latitude)) / 2), 2) +
        COS(RADIANS(latitude)) * COS(RADIANS($1)) *
        POWER(SIN(RADIANS(($2 - longitude)) / 2), 2)
    )
) ASC
LIMIT $4;

-- name: InsertEvent :exec
INSERT INTO user_events (id, article_id, event_type, user_lat, user_lon, created_at)
VALUES ($1, $2, $3, $4, $5, COALESCE($6, now()));

-- name: TrendingByLocation :many
WITH ev AS (
  SELECT
    article_id,
    CASE event_type WHEN 'click' THEN 3.0 WHEN 'view' THEN 1.0 ELSE 1.0 END AS base_weight,
    EXTRACT(EPOCH FROM (now() - created_at))/3600.0 AS age_hours,
    user_lat, user_lon
  FROM user_events
  WHERE created_at >= now() - $5
), scored AS (
  SELECT
    article_id,
    (1.0 / (1.0 + (
      6371 * 2 * ASIN(
        SQRT(
          POWER(SIN(RADIANS(($1 - user_lat))/2), 2) +
          COS(RADIANS(user_lat)) * COS(RADIANS($1)) *
          POWER(SIN(RADIANS(($2 - user_lon))/2), 2)
        )
      )
    ))) AS proximity_w,
    EXP(-$4 * age_hours) AS recency_w,
    base_weight AS type_w
  FROM ev
), agg AS (
  SELECT article_id, SUM(proximity_w * recency_w * type_w) AS trending_score
  FROM scored
  GROUP BY article_id
)
SELECT na.*, agg.trending_score
FROM agg
JOIN news_articles na ON na.id = agg.article_id
ORDER BY agg.trending_score DESC
LIMIT $3;
