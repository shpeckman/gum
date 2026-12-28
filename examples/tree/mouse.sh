#!/bin/bash
# Pick a flavor with the mouse: wheel, left, double, right and middle click

gum tree --mouse \
    --mouse.left focus \
    --mouse.left-double submit \
    --mouse.right toggle \
    --mouse.middle toggle-all \
    --header "Click to move, double click to pick, right click to toggle, middle click to toggle all:" \
    "Fruit" "  Berries" "    Strawberry" "    Blueberry" "  Citrus" "    Lemon" "    Orange" \
    "Mint" "  Spearmint" "  Peppermint" \
    "Candy" "  Cotton Candy" "  Cola"
