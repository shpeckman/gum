#!/bin/bash
# Connect items to their parent with dim lines

gum tree --expanded --guides rounded --header "Flavors:" --height 12 \
    "Fruit" "  Berries" "    Strawberry" "    Blueberry" \
    "  Citrus" "    Lemon" "    Orange" \
    "Mint" "  Spearmint" "  Peppermint"
