ALTER TABLE t_order_item ADD CONSTRAINT chk_order_item_quantity CHECK (quantity > 0);
