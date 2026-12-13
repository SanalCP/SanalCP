#!/usr/bin/env bash
# sanalcp-recovery-check sözleşme testi. CI geçici servisi verirse gerçek SQL de açılır.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d /tmp/sanalcp-recovery-check.XXXXXX)"
trap 'rm -rf "$WORK"' EXIT
MOCKBIN="$WORK/bin"; DBDIR="$WORK/db"
mkdir -p "$MOCKBIN" "$DBDIR"

cat > "$WORK/panel.sql" <<'EOF'
CREATE DATABASE /*!32312 IF NOT EXISTS*/ `panel`;
USE `panel`;
CREATE TABLE `users` (`id` bigint);
INSERT INTO `users` VALUES (1);
EOF
gzip -c "$WORK/panel.sql" > "$DBDIR/panel-2099-01-01-000000.sql.gz"

for cmd in systemctl curl nginx; do
  cat > "$MOCKBIN/$cmd" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
done
if [[ -n "${SANALCP_DRILL_CONTAINER:-}" ]]; then
  # Yalnız CI job servisine eriş; hosttaki bir mysql socket'ine bağlanma.
  [[ "${GITHUB_ACTIONS:-}" == true && "$SANALCP_DRILL_CONTAINER" =~ ^[0-9a-f]{64}$ ]]
  cat > "$MOCKBIN/mysql" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

sql() {
  docker exec -i "$SANALCP_DRILL_CONTAINER" sh -c \
    'MYSQL_PWD="$MARIADB_ROOT_PASSWORD" exec mariadb -uroot "$@"' sh "$@"
}

# Başarılı aktarımın yalnız boş tablo değil, beklenen kayıt olduğunu denetle.
if [[ "$*" == *"FROM information_schema.tables WHERE table_schema="* ]]; then
  query="${*: -1}"
  pattern="table_schema='(sanalcp_drill_[0-9]+_[0-9]+)'"
  [[ "$query" =~ $pattern ]]
  schema="${BASH_REMATCH[1]}"
  [[ "$(sql -N -B -e "SELECT id FROM \`$schema\`.users;")" == 1 ]]
fi
sql "$@"
EOF
else
  cat > "$MOCKBIN/mysql" <<'EOF'
#!/usr/bin/env bash
if [[ " $* " == *" information_schema.tables "* ]]; then echo 1; exit 0; fi
cat >/dev/null
exit 0
EOF
fi
chmod +x "$MOCKBIN"/*

OUT="$(PATH="$MOCKBIN:$PATH" SANAL_DBDIR="$DBDIR" SANAL_HEALTH=http://test \
  bash "$ROOT/assets/ops/sanalcp-recovery-check" --restore-drill --json)"
grep -q '"ok":true' <<< "$OUT"
grep -q '"status":"pass","code":"restore_drill"' <<< "$OUT"
grep -q 'geçici DB' <<< "$OUT"
if [[ -n "${SANALCP_DRILL_CONTAINER:-}" ]]; then
  schemas="$("$MOCKBIN/mysql" -N -B -e \
    "SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name = 'panel' OR schema_name REGEXP '^sanalcp_drill_';")"
  [[ "$schemas" == 0 ]]
fi
echo "✓ kurtarma sağlık kontrolü sözleşme testi geçti"
