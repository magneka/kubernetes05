#!/bin/bash
set -euo pipefail

NAMESPACE="go-products-app"
DB_USER="productsuser"
DB_PASS="productspass"
DB_NAME="productsdb"

if [ $# -eq 0 ]; then
  echo "Usage: ./scripts/restore.sh <backup_file>"
  echo "  Supports .sql and .sql.gz files"
  echo "  Example: ./scripts/restore.sh backups/backup_20260310_143000.sql.gz"
  exit 1
fi

BACKUP_FILE="$1"

if [ ! -f "$BACKUP_FILE" ]; then
  echo "Error: File '${BACKUP_FILE}' not found"
  exit 1
fi

echo "Restoring ${DB_NAME} from ${BACKUP_FILE}..."
if [[ "$BACKUP_FILE" == *.gz ]]; then
  gunzip -c "$BACKUP_FILE" | kubectl exec -i -n "$NAMESPACE" deploy/mysql -- mysql -u "$DB_USER" -p"$DB_PASS" "$DB_NAME"
else
  kubectl exec -i -n "$NAMESPACE" deploy/mysql -- mysql -u "$DB_USER" -p"$DB_PASS" "$DB_NAME" < "$BACKUP_FILE"
fi
echo "Restore complete"
