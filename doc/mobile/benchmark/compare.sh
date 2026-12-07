#!/usr/bin/env bash

set -u
export LC_ALL=en_US.UTF-8   # pour que les accents comptent pour une seule lettre
cd "$(dirname "$0")/poc"

# Nombre de lignes de code d'un fichier, sans les lignes vides ni les commentaires « // ».
count_code_lines() {
  grep -v -E '^\s*$|^\s*//' "$1" | wc -l | tr -d ' '
}

# Nombre de fichiers natifs (Android, iOS) versionnés dans les dossiers donnés.
count_native_files() {
  find "$@" -type f | wc -l | tr -d ' '
}

# Nombre de paquets npm listés dans le package-lock.json d'un PoC.
count_npm_packages() {
  grep -c '"node_modules/' "$1/package-lock.json"
}

# Résumé de « npm audit » : nombre de vulnérabilités connues par gravité.
summarize_vulnerabilities() {
  (cd "$1" && npm audit --package-lock-only 2>/dev/null) | grep -E 'vulnerabilit' | tail -1
}

expo_lines=$(count_code_lines expo/App.tsx)
rn_lines=$(count_code_lines rn/App.tsx)
swiftui_lines=$(count_code_lines swiftui/PocSwiftUI/PocSwiftUIApp.swift)

expo_native=0                                   # Expo génère android/ et ios/, rien n'est versionné
rn_native=$(count_native_files rn/android rn/ios)
swiftui_native=$(count_native_files swiftui/PocSwiftUI.xcodeproj swiftui/PocSwiftUI/Info.plist)

expo_packages=$(count_npm_packages expo)
rn_packages=$(count_npm_packages rn)
swiftui_packages=0                              # SwiftUI n'utilise que les frameworks Apple

expo_vulns=$(summarize_vulnerabilities expo)
rn_vulns=$(summarize_vulnerabilities rn)

pad() { printf '%s%*s' "$1" $(( $2 - ${#1} )) ''; }
row() { echo "$(pad "$1" 30) $(pad "$2" 8) $(pad "$3" 14) $4"; }

{
  echo "Comparaison des PoC mobiles, $(date -u +%Y-%m-%d)"
  echo
  row ""                            "Expo"            "React Native"  "SwiftUI"
  row "Produit une app Android"     "oui"             "oui"           "NON"
  row "Lignes de code de l'écran"   "$expo_lines"     "$rn_lines"     "$swiftui_lines"
  row "Fichiers natifs à maintenir" "$expo_native"    "$rn_native"    "$swiftui_native"
  row "Paquets npm"                 "$expo_packages"  "$rn_packages"  "$swiftui_packages"
  echo
  echo "Vulnérabilités connues (npm audit) :"
  echo "  Expo         : ${expo_vulns:-aucune}"
  echo "  React Native : ${rn_vulns:-aucune}"
  echo "  SwiftUI      : aucune dépendance tierce"
  echo
  echo "D'où vient la vulnérabilité d'Expo :"
  (cd expo && npm ls minimatch --package-lock-only 2>/dev/null | tail -n +2)
} | tee ../results.txt
