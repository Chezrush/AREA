# SEC-AUTH : preuve des limites d'essais

Fiche de preuve de **SEC-AUTH** (renforcement de l'authentification, 2 points,
[critères](../plan/features/fiches-sec.md)), selon `area-security_evidence.pdf`.

**Périmètre** : les critères de limitation (5 à 8) pour l'inscription, la confirmation, la connexion, la
seconde étape, la confirmation du TOTP et la réauthentification. Les critères sur les retours de redirection
(1 à 4) ne sont **pas** couverts ici : la fonctionnalité n'est donc pas complète.

## Affirmation

Un robot ne peut pas essayer des mots de passe ou des codes sans limite et sans laisser de trace.

## Scénario d'attaque

1. Quelqu'un sans secret du compte essaie des mots de passe sur une adresse e-mail connue.
2. Quelqu'un qui a le mot de passe d'un compte à second facteur essaie les codes à 6 chiffres. Un défi de
   connexion accepte 5 essais, mais un bon mot de passe peut en demander un autre, sans fin.
3. Quelqu'un qui détient une session ouverte depuis quelques minutes essaie des codes sur un enrôlement TOTP en
   attente.

## Reproduction

La boucle d'essais, sur une pile de développement uniquement (`make dev`). N'importe quelle valeur de défi
convient : c'est l'adresse qui est comptée.

```sh
for i in $(seq 1 21); do
  curl -s -o /dev/null -D - -X POST http://localhost:8080/api/v1/auth/login/second-step \
    -H 'Content-Type: application/json' \
    -d '{"challenge":"not-a-challenge","method":"totp","code":"000000","session":"bearer"}' \
    | grep -i -e '^HTTP' -e '^retry-after'
done
```

La même boucle en tests automatisés, avec toute la gateway et une fausse `identity` et de faux compteurs
(`server/internal/gateway/httpapi/secondfactor_limit_test.go`) :

```sh
make -C server test
```

| Test | Ce qu'il rejoue |
| --- | --- |
| `TestGuessingSecondStepCodesFromOneAddressIsStopped` | La boucle depuis une adresse, jusqu'au `429` |
| `TestTheChallengesOfOneAccountAreBounded` | De nouveaux défis avec le bon mot de passe, depuis plusieurs adresses |
| `TestConfirmingAnAuthenticatorIsLimited` | Des codes sur un enrôlement en attente |
| `TestARefusedCodeAtReauthenticationCounts` | Des codes refusés sur une session, avec une fausse `identity` : aucun code n'est encore une preuve de réauthentification |
| `TestRefusedChallengesStopReachingIdentity` | Le bon mot de passe encore et encore au-delà de la limite des défis |
| `TestAPassedSecondStepGivesItsChallengeBack` | Un utilisateur légitime qui se connecte souvent |

## Observation attendue

- **Avant la limite** (commit sans #504) : chaque tour de boucle répond `401`, sans fin.
- **Avec elle** : 20 réponses `401 auth.challenge_expired`, puis `429 auth.rate_limited` avec `Retry-After`. Le
  compteur tient pendant la fenêtre, 15 minutes par défaut.

La boucle `curl` n'a pas encore été enregistrée contre une pile lancée ; les tests ont été exécutés.

## Protection

`server/internal/gateway/httpapi/ratelimit.go` (règles), `session.go` et `factors.go` (appels),
`server/internal/gateway/ratelimit` (compteurs Redis, partagés par les réplicas), réglages dans
`server/cmd/gateway/.env.example`. Les limites, leurs clés et leur rétablissement :
[limites d'essais](../second-factor.md#limites-dessais) et l'[architecture](../architecture/README.md) pour
l'inscription, la confirmation et la connexion.

## Traces

Chaque essai donne une ligne `authentication attempt` de la gateway : heure, `operation`, `client_ip` et
`outcome`. Un refus par une limite est un avertissement avec `retry_after_s`. Jamais le mot de passe, le code,
le défi ni l'adresse e-mail.

`user_id` est dans la ligne d'un essai réussi qui a ouvert une session ou un défi, d'un défi refusé, et de
toute confirmation TOTP ou réauthentification, refus compris. Il n'est **pas** dans les lignes d'une seconde
étape échouée ou limitée, ni d'une connexion échouée ou limitée : la gateway ne connaît pas le compte à cet
endroit.

## Indicateurs d'une attaque

| Indicateur | Où le lire |
| --- | --- |
| Secondes étapes échouées par compte | Lignes `second_step.refused` d'`identity` (code faux, avec `user_id`, sans adresse ; un défi mort n'y est pas journalisé) ; lignes de la `gateway` `operation: second_step_challenge`, `outcome: auth.rate_limited`, avec `user_id` et `client_ip` |
| Défis ouverts et grillés par adresse IP | Lignes de la `gateway` par `client_ip` : `operation: login` avec `outcome: second_step_required` bien au-dessus des réussites de `second_step`, et les échecs de `second_step` |

Aucune alerte n'est encore levée sur ces indicateurs.

## Vérification

Lancer la boucle sur un commit antérieur à #504, puis sur celui-ci, et comparer. Abaisser une limite dans
`GATEWAY_*` raccourcit la démonstration. Pour recommencer, attendre la fin de la fenêtre ou supprimer les clés
`ratelimit:*` du Redis de développement.

## Limites

- Un utilisateur qui a oublié son mot de passe peut le [réinitialiser](../password-reset.md), ce qui garde le
  second facteur et efface les échecs de connexion de l'adresse e-mail. Toutes les limites ne sont pas levées :
  celles par adresse IP et sur les défis de connexion et la seconde étape finissent avec leur fenêtre.
- Sans Redis, les essais passent et `rate limit not enforced` est journalisé.
- Avec le mot de passe et beaucoup d'adresses, environ 50 codes par heure restent possibles, soit environ 0,4 %
  de réussite par jour.
- Qui a le mot de passe peut retarder la seconde étape du propriétaire, fenêtre après fenêtre.
- Une limite par adresse se contourne en répartissant sur beaucoup d'adresses, et derrière un proxy qui les
  masque de nombreux utilisateurs partagent la même ([limites connues](../architecture/README.md)).
