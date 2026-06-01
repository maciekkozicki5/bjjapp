#!/bin/bash
# ==============================================================
# docker/init.sh
# Uruchamia migracje i seed przy pierwszym starcie kontenera.
# PostgreSQL odpala ten skrypt automatycznie gdy data volume
# jest pusty (czyli przy pierwszym docker compose up).
# ==============================================================
set -e

SCHEMAS_DIR="/schemas"
YELLOW='\033[0;33m'
GREEN='\033[0;32m'
NC='\033[0m'

echo ""
echo "================================================"
echo "  RollDex — inicjalizacja bazy danych"
echo "================================================"

# --------------------------------------------------------------
# 1. Migracje — uruchamiane w kolejności alfabetycznej
# --------------------------------------------------------------
echo ""
echo -e "${YELLOW}→ Uruchamiam migracje...${NC}"

for f in $(ls "$SCHEMAS_DIR"/*.up.sql | sort); do
    echo "  ↳ $(basename "$f")"
    psql \
        -v ON_ERROR_STOP=1 \
        --username "$POSTGRES_USER" \
        --dbname   "$POSTGRES_DB" \
        -f "$f"
done

# --------------------------------------------------------------
# 2. Hasła ról — ustawiane z env vars, nie z SQL
#    Rola jest tworzona w 007_create_roles.up.sql z placeholderem,
#    tutaj nadpisujemy prawdziwym hasłem ze zmiennej środowiskowej.
# --------------------------------------------------------------
echo ""
echo -e "${YELLOW}→ Ustawiam hasła ról aplikacyjnych...${NC}"

psql \
    -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname   "$POSTGRES_DB" \
    <<-EOSQL
        ALTER ROLE rolldex_api  WITH PASSWORD '$ROLLDEX_API_PASSWORD';
        ALTER ROLE rolldex_seed WITH PASSWORD '$ROLLDEX_SEED_PASSWORD';
EOSQL

# --------------------------------------------------------------
# 3. Seed — dane katalogowe (pozycje + techniki)
# --------------------------------------------------------------
echo ""
echo -e "${YELLOW}→ Ładuję dane katalogowe (seed)...${NC}"

psql \
    -v ON_ERROR_STOP=1 \
    --username "$POSTGRES_USER" \
    --dbname   "$POSTGRES_DB" \
    -f "$SCHEMAS_DIR/seed_catalog.sql"

echo ""
echo -e "${GREEN}================================================${NC}"
echo -e "${GREEN}  Baza gotowa!${NC}"
echo -e "${GREEN}================================================${NC}"
echo ""
