CREATE DATABASE IF NOT EXISTS network_scans;

CREATE TABLE IF NOT EXISTS network_scans.scan_results
(
    `ip` IPv4,
    `port` UInt16,
    `protocol` LowCardinality(String),
    `ssl_tls` Boolean,
    `used_probes` Map(String, String),
    `scan_tries` UInt8,
    `sended_probes` UInt8,
    `banners` Map(String, String),
    `products` Nested(
                         probe String,
                         service String,
                         regex String,
                         softmatch Boolean,
                         vendorproductname Nullable(String),
    info Nullable(String),
    os Nullable(String),
    devicetype Nullable(String),
    cpe Array(String),
    version Nullable(String),
    hostname Nullable(String),
    error Nullable(String)
    ),
    `timestamp` DateTime,
    `total_time_spent` String,
    `hex_banners` Map(String, String),
    `banners_hashes` Nested(
                               probe_name String,
                               md5 String,
                               sha256 String,
                               simhash String
                           )
    )
    ENGINE = MergeTree()
    PARTITION BY toYYYYMM(timestamp)
    ORDER BY (ip, timestamp);