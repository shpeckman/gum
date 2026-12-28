#!/bin/bash
# Pick a deploy target from an indented menu

TARGET=$(gum tree --expanded --header "Deploy:" << 'EOF'
staging
  api
  web
production
  api
  web
EOF
) || exit

# Parents can be picked too: "production" has no slash, "production/api" does.
case "$TARGET" in
    */*) echo "Deploying ${TARGET#*/} to ${TARGET%%/*}" ;;
    *) echo "Deploying everything to $TARGET" ;;
esac
