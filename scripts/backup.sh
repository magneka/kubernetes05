#!/bin/bash
set -euo pipefail

NAMESPACE="go-products-app"
DB_USER="productsuser"
DB_PASS="productspass"
DB_NAME="productsdb"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="backups"
BACKUP_FILE="${BACKUP_DIR}/backup_${TIMESTAMP}.sql.gz"

mkdir -p "$BACKUP_DIR"

echo "Backing up ${DB_NAME} from namespace ${NAMESPACE}..."
kubectl exec -n "$NAMESPACE" deploy/mysql -- mysqldump -u "$DB_USER" -p"$DB_PASS" "$DB_NAME" | gzip > "$BACKUP_FILE"
echo "Backup saved to ${BACKUP_FILE}"
