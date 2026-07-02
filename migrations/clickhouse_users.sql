CREATE TABLE IF NOT EXISTS users_attr (
    user_id        Int64,
    country        String,
    app_version    String,
    products       Array(String),
    last_active_at DateTime DEFAULT now(),
    engagement     Float64 DEFAULT 0,   -- measured opens+2*clicks (spec #3 rollup); segmentable
    version        UInt64 DEFAULT toUnixTimestamp64Milli(now64())
) ENGINE = ReplacingMergeTree(version)
ORDER BY user_id;
