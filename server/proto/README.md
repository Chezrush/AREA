# Contrats gRPC entre services

Chaque service interne décrit son API gRPC dans `proto/area/<service>/v1/*.proto` (paquet protobuf
`area.<service>.v1`). Le dossier suit le nom du paquet, comme l'exige la règle `PACKAGE_DIRECTORY_MATCH`
de buf. Le code Go est généré dans `gen/area/<service>/v1/` par `make proto`, et il est commité.

- **Lint** : règles `STANDARD` de buf (noms, paquets versionnés, dossier égal au paquet).
- **Changements cassants** : `buf breaking` contre `main` est prévu mais pas encore branché à la CI
  (à faire avec le premier contrat). Un changement cassant
  passe par un nouveau paquet `v2`, servi en parallèle de `v1` le temps de migrer les appelants.
- **Santé** : les services n'écrivent pas leur propre RPC de santé. Ils exposent le service
  standard `grpc.health.v1.Health`, que la gateway et les healthchecks Docker interrogent.

Aucun contrat n'existe encore : le premier sera celui d'`engine` ou d'`identity` (tickets #59 et #63).
La démarche est décrite dans `HOWTOCONTRIBUTE.md`.
