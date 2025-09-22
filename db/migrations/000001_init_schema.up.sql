CREATE TABLE news_articles (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    url TEXT NOT NULL,
    publication_date TIMESTAMPTZ NOT NULL,
    source_name TEXT NOT NULL,
    category TEXT[] NOT NULL,
    relevance_score DOUBLE PRECISION NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    llm_summary TEXT
);

CREATE TABLE user_events (
    id UUID PRIMARY KEY,
    article_id UUID NOT NULL REFERENCES news_articles(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL CHECK (event_type IN ('view','click')),
    user_lat DOUBLE PRECISION NOT NULL,
    user_lon DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_news_articles_category ON news_articles USING GIN (category);
CREATE INDEX idx_news_articles_pubdate ON news_articles (publication_date DESC);
CREATE INDEX idx_news_articles_score ON news_articles (relevance_score DESC);
CREATE INDEX idx_news_articles_search ON news_articles USING GIN (
    to_tsvector('english', title || ' ' || description)
);

CREATE INDEX idx_user_events_article_time ON user_events (article_id, created_at DESC);
CREATE INDEX idx_user_events_time ON user_events (created_at DESC);
