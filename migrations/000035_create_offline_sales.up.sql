-- Walk-in / in-person sales recorded by the admin at the POS (Kasir) page.
-- Kept apart from `orders` so they never trigger checkout emails, payment
-- invoices or shipping states. Stock moves are written to the same ledger as
-- Tokopedia/Etsy (tokopedia_stock_events, order_id "pos:<sale_number>").
CREATE TABLE offline_sales (
    id             CHAR(36)     NOT NULL PRIMARY KEY,
    sale_number    VARCHAR(32)  NOT NULL,
    status         ENUM('completed', 'void') NOT NULL DEFAULT 'completed',
    subtotal       BIGINT       NOT NULL,
    discount       BIGINT       NOT NULL DEFAULT 0,
    total          BIGINT       NOT NULL,
    payment_method ENUM('cash', 'transfer', 'qris', 'card') NOT NULL,
    amount_paid    BIGINT       NOT NULL DEFAULT 0,
    change_due     BIGINT       NOT NULL DEFAULT 0,
    customer_name  VARCHAR(120) NULL,
    customer_phone VARCHAR(32)  NULL,
    note           TEXT         NULL,
    void_reason    VARCHAR(255) NULL,
    voided_at      DATETIME     NULL,
    created_by     CHAR(36)     NULL,
    created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_offline_sales_number (sale_number),
    KEY idx_offline_sales_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Name, SKU and prices are copied at sale time so history never changes
-- when a product is edited or deleted later.
CREATE TABLE offline_sale_items (
    id           CHAR(36)     NOT NULL PRIMARY KEY,
    sale_id      CHAR(36)     NOT NULL,
    product_id   CHAR(36)     NULL,
    sku          VARCHAR(64)  NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    list_price   BIGINT       NOT NULL,
    unit_price   BIGINT       NOT NULL,
    quantity     INT UNSIGNED NOT NULL,
    line_total   BIGINT       NOT NULL,
    sort_order   INT UNSIGNED NOT NULL DEFAULT 0,
    KEY idx_offline_sale_items_sale (sale_id),
    CONSTRAINT fk_offline_sale_items_sale FOREIGN KEY (sale_id) REFERENCES offline_sales (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
