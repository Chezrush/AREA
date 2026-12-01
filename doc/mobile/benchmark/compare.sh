#!/usr/bin/env bash
# Usage :  ./compare.sh
#
set -u
cd "$(dirname "$0")/poc"

lines() { grep -cvE '^\s*$|^\s*//' "$@" | awk -F: '{s+=$NF} END {print s}'; }
pkgs() { node -e 'console.log(Object.keys(require(process.argv[1]).packages).filter(k=>k).length)' "./$1/package-lock.json"; }
audit() { (cd "$1" && npm audit --package-lock-only --json 2>/dev/null) \
  | node -e 'let d="";process.stdin.on("data",c=>d+=c).on("end",()=>{const v=JSON.parse(d).metadata.vulnerabilities;console.log(`${v.critical} critique, ${v.high} haute, ${v.moderate} modérée, ${v.low} faible`)})'; }
natives() { find "$@" -type f ! -path '*/build/*' ! -path '*/Pods/*' ! -name '*.jar' 2>/dev/null | wc -l | tr -d ' '; }

{
  echo "# Comparaison des PoC mobiles — $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo
  printf '%-34s %-14s %-14s %s\n' "" "Expo" "React Native" "SwiftUI"
  printf '%-34s %-14s %-14s %s\n' "Cible Android (exigée)" "oui" "oui" "NON"
  printf '%-34s %-14s %-14s %s\n' "Lignes de l'écran" "$(lines expo/App.tsx)" "$(lines rn/App.tsx)" "$(lines swiftui/PocSwiftUI/PocSwiftUIApp.swift)"
  printf '%-34s %-14s %-14s %s\n' "Fichiers natifs versionnés" "0" "$(natives rn/android rn/ios)" "$(natives swiftui/PocSwiftUI.xcodeproj swiftui/PocSwiftUI/Info.plist)"
  printf '%-34s %-14s %-14s %s\n' "Paquets npm (lockfile)" "$(pkgs expo)" "$(pkgs rn)" "0"
  echo
  echo "Vulnérabilités connues (npm audit) :"
  echo "  expo : $(audit expo)"
  echo "  rn   : $(audit rn)"
  echo "  swiftui : aucune dépendance tierce"
  echo
  echo "Origine des vulnérabilités Expo (chemin de dépendance) :"
  (cd expo && npm ls minimatch --package-lock-only 2>/dev/null | tail -n +2)
} | tee ../results.txt
