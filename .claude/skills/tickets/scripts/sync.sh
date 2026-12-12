#!/usr/bin/env bash
# Instantané des tickets du projet AREA, en LECTURE SEULE.
# Interroge GitHub (une requête GraphQL paginée, aucune mutation) et écrit :
#   .claude/tickets/etat.json  : données brutes (une entrée par issue)
#   .claude/tickets/etat.md    : vue lisible (par statut, par epic, par personne)
# Le dossier .claude/tickets/ est ignoré par git : chacun a son propre instantané.
#
# Usage : bash .claude/skills/tickets/scripts/sync.sh
set -euo pipefail

OWNER="Chezrush"
REPO="AREA"
PROJECT_NUMBER=19

root=$(git rev-parse --show-toplevel)
out="$root/.claude/tickets"
mkdir -p "$out"

command -v gh >/dev/null || { echo "gh n'est pas installé (brew install gh)." >&2; exit 1; }
command -v jq >/dev/null || { echo "jq n'est pas installé (brew install jq)." >&2; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "gh n'est pas connecté : lancer « gh auth login » puis « gh auth refresh -s project »." >&2; exit 1; }
gh auth status 2>&1 | grep -qE "'(read:)?project'" || { echo "Le jeton gh n'a pas le scope project : lancer « gh auth refresh -s project »." >&2; exit 1; }

query='
query($owner: String!, $repo: String!, $endCursor: String) {
  repository(owner: $owner, name: $repo) {
    issues(first: 100, after: $endCursor, states: [OPEN, CLOSED], orderBy: {field: CREATED_AT, direction: ASC}) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number title state url updatedAt body
        parent { number }
        subIssuesSummary { total completed }
        labels(first: 20) { nodes { name } }
        milestone { title dueOn }
        assignees(first: 5) { nodes { login } }
        projectItems(first: 5) {
          nodes {
            id
            project { number }
            status: fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
            prio: fieldValueByName(name: "Priority") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
            size: fieldValueByName(name: "Size") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
            estimate: fieldValueByName(name: "Estimate") { ... on ProjectV2ItemFieldNumberValue { number } }
            start: fieldValueByName(name: "Start date") { ... on ProjectV2ItemFieldDateValue { date } }
            target: fieldValueByName(name: "Target date") { ... on ProjectV2ItemFieldDateValue { date } }
          }
        }
      }
    }
  }
}'

gh api graphql --paginate -F owner="$OWNER" -F repo="$REPO" -f query="$query" \
  --jq '.data.repository.issues.nodes[]' \
| jq -s --argjson p "$PROJECT_NUMBER" '
  map({
    number, title, url, updatedAt,
    state,
    parent: (.parent.number // null),
    sub: .subIssuesSummary,
    labels: [.labels.nodes[].name],
    type: ([.labels.nodes[].name | select(startswith("type:")) | ltrimstr("type:")] | first // "?"),
    milestone: (.milestone.title // null),
    assignees: [.assignees.nodes[].login],
    inProject: ([.projectItems.nodes[] | select(.project.number == $p)] | length > 0),
    status: ([.projectItems.nodes[] | select(.project.number == $p) | .status.name] | first // null),
    prio: ([.projectItems.nodes[] | select(.project.number == $p) | .prio.name] | first // null),
    itemId: ([.projectItems.nodes[] | select(.project.number == $p) | .id] | first // null),
    size: ([.projectItems.nodes[] | select(.project.number == $p) | .size.name] | first // null),
    estimate: ([.projectItems.nodes[] | select(.project.number == $p) | .estimate.number] | first // null),
    start: ([.projectItems.nodes[] | select(.project.number == $p) | .start.date] | first // null),
    target: ([.projectItems.nodes[] | select(.project.number == $p) | .target.date] | first // null),
    body: (.body // "")
  })' > "$out/etat.json"

now=$(date '+%Y-%m-%d %H:%M')

jq -r --arg now "$now" '
  def ligne: "- #\(.number) [\(.type)] \(.title) — \(if (.assignees|length)>0 then (.assignees|join(", ")) else "non assignée" end) · \(.milestone // "sans milestone")\(if .prio then " · " + .prio else "" end)\(if .parent then " · epic #\(.parent)" else "" end)\(if (.labels|index("bloqué")) then " · BLOQUÉE" else "" end)";
  . as $all
  | ($all | map(select(.state == "OPEN"))) as $open
  | "# État des tickets (instantané du \($now))",
    "",
    "Source : Chezrush/AREA + Project n° 19. Fichier local, régénéré par sync.sh, à ne pas éditer.",
    "",
    "Issues : \($all|length) (\($open|length) ouvertes, \(($all|length) - ($open|length)) fermées)",
    "",
    "## Par statut (issues ouvertes)",
    ( ["In progress","In review","Ready","Backlog","STORY","EPIC"] as $order
      | ($open | group_by(.status // "(sans statut)")
         | sort_by(.[0].status as $s | ($order | index($s)) // 99))[]
      | "", "### \(.[0].status // "(sans statut)") (\(length))", (.[] | ligne) ),
    "",
    "## Epics",
    ( $all | map(select(.type == "epic"))
      | if length == 0 then "_Aucune epic._" else .[] |
          . as $e
          | "", "### #\($e.number) \($e.title) — \($e.state) · \($e.sub.completed)/\($e.sub.total) sous-issues fermées",
            ( $all | map(select(.parent == $e.number))[]
              | "- [\(if .state == "CLOSED" then "x" else " " end)] #\(.number) \(.title) — \(.status // "sans statut") · \(if (.assignees|length)>0 then (.assignees|join(", ")) else "non assignée" end)" )
        end ),
    "",
    "## Charge en cours par personne (In progress, WIP ≤ 2)",
    ( $open | map(select(.status == "In progress"))
      | map(.assignees[] as $a | {a: $a, n: .number}) | group_by(.a)
      | if length == 0 then "_Personne n’a d’issue en cours._" else .[] |
          "- \(.[0].a) : \(length) (\(map("#\(.n)") | join(", ")))\(if length > 2 then " ⚠ WIP dépassé" else "" end)"
        end ),
    "",
    "## Anomalies à corriger",
    ( [ ($open[] | select(.inProject | not) | "- #\(.number) n’est pas dans le Project"),
        ($open[] | select(.inProject and .status == null) | "- #\(.number) n’a pas de statut"),
        ($open[] | select((.assignees|length) == 0) | "- #\(.number) n’est pas assignée"),
        ($open[] | select(.milestone == null) | "- #\(.number) n’a pas de milestone"),
        ($open[] | select(.type == "?") | "- #\(.number) n’a pas de label type:*"),
        ($open[] | select(.labels|index("type:feature")) | "- #\(.number) porte encore type:feature (à remplacer par type:story)"),
        ($open[] | select(.type == "story" and .parent == null) | "- #\(.number) est une story sans epic parente"),
        ($all[] | select(.state == "CLOSED" and .inProject and .status != "Done") | "- #\(.number) est fermée mais son statut est \(.status // "vide")")
      ] | if length == 0 then "_Aucune._" else .[] end )
' "$out/etat.json" > "$out/etat.md"

echo "Instantané écrit : $out/etat.md ($(jq length "$out/etat.json") issues)"
