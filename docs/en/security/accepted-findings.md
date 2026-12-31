# Accepted security findings

Findings of the security scans that are accepted on purpose (code contract, section 14). Each one
says why, what limits the risk and how the scan ignores it. No secret value is written here.

## gitleaks: public development keys

| | |
| --- | --- |
| Rule | `generic-api-key` |
| Where | `.env.example`: `CONNECTOR_TOKEN_KEY`, `GATEWAY_TOKEN_SIGNING_KEY` and `IDENTITY_TOTP_KEY`. `server/internal/connector/config_test.go`: the same `CONNECTOR_TOKEN_KEY`. `server/internal/platform/authtoken/token_test.go`: the gateway pair. Both tests check that the keys are refused outside development |
| Why accepted | The stack must start from a copy of `.env.example` without generating keys. These keys are public by design and protect no real data |
| Compensating measures | `connector`, `gateway`, `identity` and each service refuse these keys when their `<SERVICE>_ENVIRONMENT` is not `development`. A service without that variable counts as development: **a deployment must set it and replace the keys**, as `.env.example` says |
| Exclusion | `.gitleaks.toml` lifts the `generic-api-key` rule for these three exact values in `.env.example` and `config_test.go`: another value there is still reported, and so are these values where the rule matches them in another file. The rule does not match `token_test.go`, which therefore needs no exclusion |
