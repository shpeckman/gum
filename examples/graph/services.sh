#!/bin/bash
# Select a service from dependency lanes with several independent roots

SERVICE=$(gum graph \
	--header "Service to restart:" \
	--message.foreground 252 \
	--height 12 <<'EOF'
{"id":"gateway","parents":["api","assets"],"label":"Gateway"}
{"id":"api","parents":["database","cache"],"label":"API"}
{"id":"assets","parents":["storage"],"label":"Asset CDN"}
{"id":"metrics","parents":["database"],"label":"Metrics"}
{"id":"database","label":"PostgreSQL"}
{"id":"cache","label":"Redis"}
{"id":"storage","label":"Object storage"}
{"id":"standalone","label":"Standalone worker"}
EOF
) || exit

echo "Selected service: $SERVICE"
