#!/bin/bash
# Select a stage from a build and deployment pipeline

STAGE=$(gum graph --header "Pipeline stage:" --height 10 <<'EOF'
{"id":"deploy","parents":["test","package"],"label":"Deploy"}
{"id":"test","parents":["build"],"label":"Run tests"}
{"id":"package","parents":["build"],"label":"Build package"}
{"id":"build","parents":["lint"],"label":"Compile"}
{"id":"lint","label":"Lint"}
EOF
) || exit

echo "Selected pipeline stage: $STAGE"
