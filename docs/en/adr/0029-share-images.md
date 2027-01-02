# ADR 0029: Share images drawn by the gateway

- **Status**: Proposed
- **Date**: 2026-12-31
- **Deciders**: Chezrush; the group still has to confirm
- **Milestone**: Final Product (#280, #281)
- **Supersedes**: -
- **Superseded by**: -

## Context

A link pasted in Discord, WhatsApp or a social network shows the picture that the page names in its Open
Graph tags. The design has one card per kind of page (`OgCard` in `packages/ui`, 1200 x 630), and asks
for less than 300 ms, a default picture when the drawing fails, and one address per version of a card.

Some cards hold data (the title of an AREA, its services), so they cannot all be files made at build
time. The design proposes Satori, which turns JSX into SVG, then resvg, which turns SVG into PNG.

## Options

| Renderer | For | Against, for this project |
|---|---|---|
| A. Go, in `gateway`, with [`golang.org/x/image`](https://pkg.go.dev/golang.org/x/image) (chosen) | No service nor runtime to add; the data and the access rules are one gRPC call away; 14 ms per card | The layout is written a second time, in Go: a change of `OgCard` has to be copied by hand |
| B. Satori and resvg in a Node service | Closest to the design, JSX | A sixth service, the only one in Node on the server, for one route; Satori covers a part of CSS and could not reuse `OgCard`, which is written in Tailwind |
| C. A headless browser that opens the story of the card | The exact card | Hundreds of megabytes of memory on a shared VPS, and a browser that receives text written by users |
| D. One static picture for the whole site | Nothing to write | An AREA or a template cannot show its name |

**Decision: A.** `golang.org/x/image` is maintained by the Go team, under the BSD 3-clause licence, and is
the fourth `golang.org/x` module of the server. `govulncheck` checks it in CI like the others.

## Decisions

- **The picture of the site is drawn when the gateway starts**, in each language, and kept in memory. It
  stands in for every other card, so it cannot depend on a drawing that could fail.
- **The other cards are drawn on demand and kept by content**, 200 at most: a title that changes gives
  another card, and nothing has to be invalidated. Anyone can ask for them, so two are drawn at once, and a
  request that waits longer than `GATEWAY_SHARE_IMAGE_TIMEOUT` gets the picture of the site.
- **A picture always comes back, with status 200.** An unknown or unpublished template gives the one of the
  site. So does a failure, whose answer is kept for a minute only: a service that is down or slow is a
  warning in the log, any other failure an error sent to GlitchTip. This stand-in is never kept for a year.
- **`GetTemplateCard` of `workflow` needs no user.** It returns what the list of the Store shows of a
  published template. `GetTemplate` stays closed: it tells which services the user has connected.
- **Addresses are under `/og/`, at the root of the site**, with English names (`/og/default.png`, `/og/templates/{slug}.png`), and
  described in `api/openapi.yaml` like every other route. `?lang=` chooses the language; an unknown one
  gives English rather than an error, which a messenger would show as a link without picture.
- **[CODE_CONTRACT § 7](../CODE_CONTRACT.md) must be amended**: it lists the routes allowed outside `/v1`,
  and `/og/` is not among them. A change of the contract needs two approvals, so it is not made here.
- **The version is the start of the SHA-256 of the file.** With the current version in `?v=`, the answer
  can be kept for a year; with an old one or none, for an hour. A page that forgets to change `v` can
  therefore not freeze an old picture.
- **A text is data**: it is bounded to 300 characters, and what neither font can draw (an emoji) is
  left out. A title gets smaller until it fits, and is cut only at the smallest size.
- **Latin, Greek and Cyrillic are covered; Chinese, Japanese and Arabic are not.** A card whose title has no
  character left is not drawn: the one of the site takes its place.
- **The fonts and the logos are copied under `server/`**, because the build of the
  service cannot read `packages/`. A test of `packages/ui-tokens` fails when a logo, the poster font or a
  color differs from its copy. The Inter files come from its release, and no test compares them.

## Differences with the design

- The card of a template shows its summary, and neither an author nor a number of installs: the templates are
  written by the team, and installs are not counted.
- The design has no card on grenadine: it gets the pale disc of pistache and curacao.
- The cards show the real logos of the services, as the design files do, where the stories show initials.
- A long title gets smaller until it fits: in English, the card of the site overflows in the story.

## Consequences

**Positive**

- Measured on 2026-12-31 in a container limited to one CPU: 4 ms to receive the default card through
  Traefik, 90 KB. The longest title takes 17 ms to draw. WhatsApp [asks for less than 600 KB](https://developers.facebook.com/documentation/business-messaging/whatsapp/link-previews/), and
  sites report that it drops pictures from 300 KB: tests keep the card of the site and those of the official templates
  under 300 KB.
- No new process, port or secret.

**Negative and accepted costs**

- Each request for the picture of a template asks `workflow` and `connector` what it shows, even when it is
  already drawn: a template that leaves the Store then disappears at once from the gateway.
- Two sources for one layout (`OgCard` and Go). The stories stay the reference.
- 1.3 MB of fonts in the binary of the gateway.
- The gateway draws, which is presentation. It is the only service that already answers the public over
  HTTP, and the package `shareimage` depends on none of the rest of it.
