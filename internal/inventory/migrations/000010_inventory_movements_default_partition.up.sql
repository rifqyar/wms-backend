CREATE TABLE IF NOT EXISTS inventory.inv_inventory_movements_default
PARTITION OF inventory.inv_inventory_movements
DEFAULT;
