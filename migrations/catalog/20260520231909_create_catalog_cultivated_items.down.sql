DROP TRIGGER IF EXISTS trg_cultivated_items_updated_at ON catalog.cultivated_items;
DROP FUNCTION IF EXISTS catalog_set_updated_at();
DROP TABLE IF EXISTS catalog.cultivated_items;
DROP SCHEMA  IF EXISTS catalog;