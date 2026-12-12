# Contrats gRPC entre services

Chaque service interne décrit son API gRPC dans `proto/area/<service>/v1/*.proto` (paquet protobuf
`area.<service>.v1`). Le code Go est généré dans `gen/` par `make proto`, et il est commité.

- **Lint** : règles `STANDARD` de buf (noms, paquets versionnés, commentaires).
- **Changements cassants** : la CI compare avec `main` (`buf breaking`). Un changement cassant
  passe par un nouveau paquet `v2`, servi en parallèle de `v1` le temps de migrer les appelants.
- **Santé** : les services n'écrivent pas leur propre RPC de santé. Ils exposent le service
  standard `grpc.health.v1.Health`, que la gateway et les healthchecks Docker interrogent.

The folder repeats the package name (`area/<service>/v1` for `area.<service>.v1`), as the buf
`PACKAGE_DIRECTORY_MATCH` rule requires. Contracts: `area/engine/v1` (engine). The steps are in
`HOWTOCONTRIBUTE.md`.
