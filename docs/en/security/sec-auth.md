# SEC-AUTH: evidence of the attempt limits

Evidence sheet of **SEC-AUTH** (authentication hardening, 2 points,
[criteria](../plan/features/fiches-sec.md)), in the form of `area-security_evidence.pdf`.

**Scope**: the rate-limit criteria (5 to 8) for registration, confirmation, login, second step, TOTP
confirmation and re-authentication. The callback criteria (1 to 4) are **not** covered here, so the
feature is not complete.

## Claim

A bot cannot try passwords or codes without limit and without leaving a trace.

## Attack scenario

1. Somebody without an account secret tries passwords on a known email address.
2. Somebody who has the password of an account with a second factor tries the 6-digit codes. A login
   challenge takes 5 attempts, but a right password can ask for another one, without end.
3. Somebody who holds a session opened a few minutes ago tries codes on a pending TOTP enrollment.

## Reproduction

The guessing loop, on a development stack only (`make dev`). Any challenge value will do: the address
is counted.

```sh
for i in $(seq 1 21); do
  curl -s -o /dev/null -D - -X POST http://localhost:8080/api/v1/auth/login/second-step \
    -H 'Content-Type: application/json' \
    -d '{"challenge":"not-a-challenge","method":"totp","code":"000000","session":"bearer"}' \
    | grep -i -e '^HTTP' -e '^retry-after'
done
```

The same loop as automated tests, with the whole gateway and a fake `identity` and counter store
(`server/internal/gateway/httpapi/secondfactor_limit_test.go`):

```sh
make -C server test
```

| Test | What it replays |
| --- | --- |
| `TestGuessingSecondStepCodesFromOneAddressIsStopped` | The loop from one address, until `429` |
| `TestTheChallengesOfOneAccountAreBounded` | New challenges with the right password, from several addresses |
| `TestConfirmingAnAuthenticatorIsLimited` | Codes on a pending enrollment |
| `TestARefusedCodeAtReauthenticationCounts` | Refused codes on a session, with a fake `identity`: no code is a proof of re-authentication yet |
| `TestRefusedChallengesStopReachingIdentity` | The right password again and again past the challenge limit |
| `TestAPassedSecondStepGivesItsChallengeBack` | A legitimate user signing in many times |

## Expected observation

- **Before the limit** (commit without #504): every turn of the loop answers `401`, for ever.
- **With it**: 20 answers `401 auth.challenge_expired`, then `429 auth.rate_limited` with
  `Retry-After`. The counter holds for the window, 15 minutes by default.

The `curl` loop has not yet been recorded against a running stack; the tests have been run.

## Protection

`server/internal/gateway/httpapi/ratelimit.go` (rules), `session.go` and `factors.go` (calls),
`server/internal/gateway/ratelimit` (Redis counters, shared by the replicas), settings in
`server/cmd/gateway/.env.example`. Limits, their keys and how they recover:
[attempt limits](../second-factor.md#attempt-limits) and the
[architecture](../architecture/README.md) for registration, confirmation and login.

## Records

Each attempt is one `authentication attempt` line of the gateway: time, `operation`, `client_ip` and
`outcome`. A refusal by a limit is a warning with `retry_after_s`. Never the password, the code, the
challenge or the email address.

`user_id` is in the line of a successful attempt that opened a session or a challenge, of a refused
challenge, and of every TOTP confirmation and re-authentication, refusals included. It is **not** in the
lines of a failed or limited second step, nor of a failed or limited login: the gateway does not know the
account there.

## Indicators of an attack

| Indicator | Where to read it |
| --- | --- |
| Failed second steps per account | `identity` lines `second_step.refused` (wrong code, with `user_id`, no address; a dead challenge is not logged there); `gateway` lines `operation: second_step_challenge`, `outcome: auth.rate_limited`, with `user_id` and `client_ip` |
| Challenges opened and burnt per IP address | `gateway` lines by `client_ip`: `operation: login` with `outcome: second_step_required` far above the `second_step` successes, and `second_step` failures |

Nothing raises an alert on them yet.

## Verification

Run the loop on a commit before #504, then on this one, and compare. Lowering a limit in
`GATEWAY_*` shortens the demonstration. To start again, wait for the window or delete the
`ratelimit:*` keys of the development Redis.

## Limits

- A user who forgot their password can [reset it](../password-reset.md), which keeps the second factor and
  clears the failed logins of the e-mail address. It does not lift every limit: those per IP address and on
  login challenges and second steps end with their window.
- Without Redis the attempts pass, and `rate limit not enforced` is logged.
- With the password and many addresses, about 50 codes an hour stay possible, about 0.4 % of success a
  day.
- Somebody who has the password can delay the second step of the owner, window after window.
- A limit per address can be spread over many addresses, and behind a proxy that hides them many users
  share one ([known limits](../architecture/README.md)).
