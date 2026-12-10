# Contrats gRPC entre services

Chaque service interne décrit son API gRPC dans `proto/<service>/v1/*.proto` (paquet protobuf
`area.<service>.v1`). Le code Go est généré dans `gen/` par `make proto`, et il est commité.

- **Lint** : règles `STANDARD` de buf (noms, paquets versionnés, commentaires).
- **Changements cassants** : la CI compare avec `main` (`buf breaking`). Un changement cassant
  passe par un nouveau paquet `v2`, servi en parallèle de `v1` le temps de migrer les appelants.
- **Santé** : les services n'écrivent pas leur propre RPC de santé. Ils exposent le service
  standard `grpc.health.v1.Health`, que la gateway et les healthchecks Docker interrogent.

Aucun contrat n'existe encore : le premier sera celui d'`identity` (inscription, connexion),
avec la tâche T026. La démarche est décrite dans `HOWTOCONTRIBUTE.md`.
