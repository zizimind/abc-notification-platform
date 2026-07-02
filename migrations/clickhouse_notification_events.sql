CREATE TABLE IF NOT EXISTS notification_events (
    nid          String,
    campaign_id  Int64,
    user_id      Int64,
    channel      LowCardinality(String),
    type         LowCardinality(String),
    reason       String DEFAULT '',
    ts           DateTime64(3) DEFAULT now64()
) ENGINE = MergeTree
ORDER BY (campaign_id, ts);
