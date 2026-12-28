#!/bin/bash
# Pick a flavor from a tree with custom prefixes, colors and padding

# Flags can also be set with environment variables.
export GUM_TREE_CURSOR="→ "
export GUM_TREE_CURSOR_FOREGROUND=42

gum tree --expanded --indent 4 --padding "1 2" \
    --expanded-prefix "[-] " --collapsed-prefix "[+] " --leaf-prefix "    " \
    --prefix.foreground 214 --header.foreground 212 --header "Flavors" \
    "Fruit" "  Strawberry" "  Banana" \
    "Mint" "  Spearmint" "  Peppermint"
