#!/usr/bin/env bash
# Hook PreToolUse (Bash) : contrôle les `git commit` et `git push` lancés par Claude.
# - Par défaut, les deux sont bloqués : ce sont les membres qui commitent et poussent.
# - Un membre peut les autoriser pour sa seule machine, dans `.claude/settings.local.json` (ignoré par git) :
#   { "env": { "AREA_CLAUDE_GIT": "ask" } }. Chaque commit et chaque push demande alors une confirmation.
# - Dans tous les cas : pas de push forcé, pas de push sur main (main n'est pas forcément protégée par GitHub).
# Code de sortie 2 = action bloquée, le message sur stderr est renvoyé à Claude.

input=$(cat)
project="${CLAUDE_PROJECT_DIR:-.}"
git_call='(^|[;&|(]|[[:space:]])git([[:space:]]+-[Cc][[:space:]]+[^[:space:]]+)*[[:space:]]+'

# Sans jq, impossible de lire la commande : on bloque tout ce qui ressemble à un commit ou à un push.
if ! command -v jq >/dev/null 2>&1; then
  if grep -qE 'git[[:space:]]+(commit|push)' <<<"$input"; then
    echo "jq est introuvable : git commit et git push sont bloqués." >&2
    exit 2
  fi
  exit 0
fi

cmd=$(jq -r '.tool_input.command // ""' <<<"$input")

# Rien à vérifier si la commande ne contient ni commit ni push.
grep -qE "${git_call}(commit|push)([[:space:];&|)]|\$)" <<<"$cmd" || exit 0

if grep -qE "${git_call}push([[:space:];&|)]|\$)" <<<"$cmd"; then
  if grep -qE '[[:space:]](--force|--force-with-lease|-f)([[:space:]=]|$)' <<<"$cmd"; then
    echo "Push forcé interdit par le hook du projet. Si c'est vraiment nécessaire, l'utilisateur le fait lui-même." >&2
    exit 2
  fi

  branch=$(git -C "$project" branch --show-current 2>/dev/null)

  # Push explicite vers main (git push origin main, HEAD:main, refs/heads/main) ou depuis main.
  if grep -qE '([[:space:]]|:)(refs/heads/)?main([[:space:]]|$)' <<<"$cmd" || [ "$branch" = "main" ]; then
    echo "Pas de push sur main : crée une branche, pousse-la et ouvre une PR liée à son issue." >&2
    exit 2
  fi
fi

opt_in=$(jq -r '.env.AREA_CLAUDE_GIT // ""' "$project/.claude/settings.local.json" 2>/dev/null)

if [ "$opt_in" = "ask" ]; then
  jq -n '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask",
    permissionDecisionReason: "git commit / git push : à valider par le membre."}}'
  exit 0
fi

echo "git commit et git push sont réservés aux membres : indique les fichiers à ajouter et le message de commit." >&2
exit 2
