# Commandes `gh` du suivi des tickets

Dépôt `Chezrush/AREA`, Project n° 19 de l'utilisateur `Chezrush`. Les commandes marquées ✏️ **écrivent** sur GitHub : elles ne se lancent qu'après affichage et « ok » explicite (voir la règle absolue de `SKILL.md`).

## Lecture

```bash
gh auth status                                                     # scopes repo + project ?
gh label list -R Chezrush/AREA --limit 200
gh api repos/Chezrush/AREA/milestones -X GET -f state=all --jq '.[] | "\(.number)\t\(.title)\t\(.state)\t\(.due_on)"'
gh project view 19 --owner Chezrush --format json --jq .id          # id du Project (PVT_…)
gh project field-list 19 --owner Chezrush --format json             # ids des champs et des options
gh project item-list 19 --owner Chezrush --format json --limit 500
gh issue list -R Chezrush/AREA --state all --search "<mots-clés>"
gh issue view <N> -R Chezrush/AREA --json number,title,state,labels,milestone,assignees,projectItems
gh api repos/Chezrush/AREA/issues/<N>/sub_issues --jq '.[] | "#\(.number) \(.state) \(.title)"'
bash .claude/skills/tickets/scripts/sync.sh                         # instantané complet
```

## ✏️ Labels

```bash
gh label create "type:epic" -R Chezrush/AREA --color 3E1F79 --description "Objectif produit découpé en user stories" --force
```

`--force` met à jour un label existant au lieu d'échouer. Une ligne par label de `taxonomie.md`.

Relabelliser une issue : `gh issue edit <N> -R Chezrush/AREA --remove-label "type:feature" --add-label "type:story"`.

## ✏️ Milestones

```bash
gh api repos/Chezrush/AREA/milestones -X POST \
  -f title="MVP" -f due_on="2026-12-15T23:59:59Z" \
  -f description="Produit déployable, workflow trigger + 2 réactions + 1 condition, CI, OpenAPI servie"
```

Modifier : `gh api repos/Chezrush/AREA/milestones/<numéro> -X PATCH -f due_on=…`. Fermer : `-X PATCH -f state=closed`.

## Champs du Project

Les champs (`Status`, `Priority`, `Size`, `Estimate`, `Start date`, `Target date`) existent déjà : voir `taxonomie.md`. Un champ manquant se crée avec `gh project field-create 19 --owner Chezrush --name … --data-type …` ✏️.

## ✏️ Créer une issue et la ranger

```bash
# 1. Créer (corps dans un fichier du scratchpad)
gh issue create -R Chezrush/AREA --title "<titre>" --body-file <fichier> \
  --assignee <login> --label "type:story" --label "area:auth" --milestone "MVP"

# 2. Ajouter au Project (renvoie l'id de l'item, PVTI_…)
gh project item-add 19 --owner Chezrush --url <url-issue> --format json --jq .id

# 3. Statut (single select)
gh project item-edit --id <item-id> --project-id <project-id> --field-id <status-field-id> --single-select-option-id <option-id>
# 4. Nombre / date
gh project item-edit --id <item-id> --project-id <project-id> --field-id <field-id> --number 1.5
gh project item-edit --id <item-id> --project-id <project-id> --field-id <field-id> --date 2026-12-08
```

`gh issue create --project` ne marche pas avec les Projects actuels (il appelle l'API des Projects classiques, supprimée) : on crée puis on ajoute.

## ✏️ Rattacher une story à son epic (sous-issue)

L'API attend l'**id interne** de l'enfant, pas son numéro.

```bash
child_id=$(gh api repos/Chezrush/AREA/issues/<N-enfant> --jq .id)          # lecture
gh api repos/Chezrush/AREA/issues/<N-epic>/sub_issues -X POST -F sub_issue_id="$child_id"
```

Détacher : `gh api repos/Chezrush/AREA/issues/<N-epic>/sub_issue -X DELETE -F sub_issue_id=<id>`.

## ✏️ Commenter, fermer

```bash
gh issue comment <N> -R Chezrush/AREA --body "<texte>"
gh issue close <N> -R Chezrush/AREA --reason completed --comment "<pourquoi>"
```

## Vérifier après écriture

```bash
gh issue view <N> -R Chezrush/AREA --json assignees,labels,milestone,projectItems
bash .claude/skills/tickets/scripts/sync.sh
```

En cas d'échec partiel (issue créée mais pas ajoutée au Project, ou pas rattachée à l'epic), compléter ce qui manque. Ne jamais recréer l'issue.
