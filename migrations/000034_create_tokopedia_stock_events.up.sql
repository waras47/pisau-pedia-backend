-- Ledger of Tokopedia (TikTok Shop) order lines applied to website stock by
-- the n8n sync. The UNIQUE key makes every (order, sku, action) count once,
-- so a retried or overlapping sync run can never deduct the same sale twice.
CREATE TABLE tokopedia_stock_events (
    id            CHAR(36)     NOT NULL PRIMARY KEY,
    order_id      VARCHAR(64)  NOT NULL,
    sku           VARCHAR(64)  NOT NULL,
    action        ENUM('deduct', 'restore') NOT NULL,
    status        VARCHAR(32)  NOT NULL,
    requested_qty INT UNSIGNED NOT NULL,
    applied_qty   INT UNSIGNED NOT NULL,
    product_id    CHAR(36)     NULL,
    stock_after   INT UNSIGNED NULL,
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_tokopedia_stock_events_line (order_id, sku, action),
    KEY idx_tokopedia_stock_events_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
