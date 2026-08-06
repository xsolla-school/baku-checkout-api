#!/bin/bash
set -euo pipefail

# Apply migrations in the logical order. The migration filenames are
# inconsistent (7-digit prefixes like 0000005 and " up copy.sql" suffixes),
# so a plain lexicographic glob would not order them correctly.
migrations=(
  000001_create_items.up.sql
  000002_create_orders.up.sql
  000003_create_order_items.up.sql
  000004_seed_data.up.sql
  0000005_create_line_items.up.sql
  "0000006_copy_from_order_items_to_line_items.up copy.sql"
  "0000007_drop_order_items_table.up copy.sql"
  000008_change_integer_to_big_int.up.sql
   000009_create_carts_table.up.sql
   000010_create_users_table.up.sql
   000011_create_refresh_tokens_table.up.sql
)

for f in "${migrations[@]}"; do
  echo "Applying $f"
  # 0000007's "up copy" file is actually a duplicate of 000003 (it re-creates
  # order_items and its indexes, which already exist). Run it verbatim but
  # tolerate the resulting "already exists" errors; everything else aborts on
  # the first failure via ON_ERROR_STOP.
  if [ "$f" = "0000007_drop_order_items_table.up copy.sql" ]; then
    psql -U postgres -d postgres -f "/migrations/$f"
  else
    psql -v ON_ERROR_STOP=1 -U postgres -d postgres -f "/migrations/$f"
  fi
done
