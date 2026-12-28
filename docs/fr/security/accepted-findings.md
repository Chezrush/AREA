> **Traduction** de [`security/accepted-findings.md`](../../en/security/accepted-findings.md). En cas d'écart, la version anglaise fait foi.

# Résultats de sécurité acceptés

Résultats des scans de sécurité acceptés volontairement (contrat de code, section 14). Chacun dit
pourquoi, ce qui limite le risque et comment le scan l'ignore. Aucune valeur secrète n'est écrite ici.

## gitleaks : clés de développement publiques

| | |
| --- | --- |
| Règle | `generic-api-key` |
| Où | `.env.example` : `CONNECTOR_TOKEN_KEY`, `GATEWAY_TOKEN_SIGNING_KEY` et `IDENTITY_TOTP_KEY`. `server/internal/connector/config_test.go` : la même `CONNECTOR_TOKEN_KEY`. `server/internal/platform/authtoken/token_test.go` : la paire du gateway. Les deux tests vérifient que les clés sont refusées hors développement |
| Pourquoi accepté | La pile doit démarrer à partir d'une copie de `.env.example` sans générer de clés. Ces clés sont publiques par conception et ne protègent aucune donnée réelle |
| Mesures compensatoires | `connector`, `gateway`, `identity` et chaque service refusent ces clés quand leur `<SERVICE>_ENVIRONMENT` n'est pas `development`. Un service sans cette variable compte comme développement : **un déploiement doit la définir et remplacer les clés**, comme le dit `.env.example` |
| Exclusion | `.gitleaks.toml` lève la règle `generic-api-key` pour ces trois valeurs exactes dans `.env.example` et `config_test.go` : une autre valeur y est toujours signalée, de même que ces valeurs là où la règle les reconnaît dans un autre fichier. La règle ne reconnaît pas `token_test.go`, qui n'a donc besoin d'aucune exclusion |
