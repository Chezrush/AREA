# ADR 0030: Public pages written at build time

- **Status**: Proposed
- **Date**: 2026-12-31
- **Deciders**: Chezrush; the group still has to confirm
- **Milestone**: Final Product (#776, #777, #778)
- **Supersedes**: -
- **Superseded by**: -

## Context

[ADR 0005](0005-client-web.md) chose a SPA, because an application behind a login has nothing to index. The
product now gets pages that anyone can read: a home page and one page per template. A SPA answers every
address with the same empty document. Search engines may run its JavaScript later; messengers, and most
crawlers of AI assistants, never do. Before this decision, `/robots.txt` and any mistyped file also
answered `200` with that document, and staging could be indexed.

## Options

| Option | For | Against, for this project |
|---|---|---|
| A. Pages rendered with React during the web build, served as files without a script (chosen) | The components of AREA UI; no server to add; nothing to download but HTML, CSS and fonts | A page changes only with a deployment; nothing on it can react to a click |
| B. The same pages, hydrated in the browser | Interactive | About 360 KB of compressed JavaScript for pages made of text and links |
| C. A server that renders at each request (Next.js, or Node beside nginx) | Fresh data | What ADR 0005 ruled out: a second server between the browser and the API |
| D. A static site generator (Astro) | Made for this | A second framework, a second build and a second way to use the components |

**Decision: A.** ADR 0005 stands: the application is still a SPA. If a public page needs an interaction one
day, it loads a script of its own, not the application. There are two, for the theme and for the wheel: see below.

## Decisions

- **A public page is an entry in [`web/src/site/render.tsx`](../../../web/src/site/render.tsx).** Its addresses,
  tags, structured data, place in the sitemap and in `llms.txt` follow. The build writes them in
  `web/dist/site/`, and fails if a page names an image or a font that the application does not have.
- **The services and the templates come from the server**, read during the build from their manifests and
  from `server/templates/`. A service that needs no account is not shown.
- **One address per language**: `/…` in English, `/fr/…` in French, linked with `hreflang`. No redirect
  by browser language: a crawler would see one language only.
- **One image for every host.** The build writes a placeholder origin and
  [`web/nginx/site.sh`](../../../web/nginx/site.sh) replaces it with `SITE_ORIGIN` when the container starts.
- **Nothing is indexed unless production says so.** `X-Robots-Tag: noindex` is the default of nginx, removed
  from the public pages and files when `SITE_ENVIRONMENT` is `production`. The application keeps it everywhere.
  `robots.txt` does not hide these addresses, since a crawler has to read the header.
- **`/` depends on the session cookie**: the application for a browser that holds one, the home page
  otherwise. nginx reads only whether the cookie is there; the gateway still decides who is signed in.
- **AI crawlers are welcome**, training included: the public pages hold nothing private.
- **What moves is CSS** ([`web/src/site/site.css`](../../../web/src/site/site.css)): the scenes of the home page follow
  the scroll with scroll-driven animations, so no script moves an element. Each element has its final state in its
  own style: a browser without these animations, or a person who asked for less motion, gets the whole page, still.
  Only the scene that shows how a workflow is built plays by itself, in a loop that a checkbox pauses (WCAG 2.2.2). It waits for the
  visitor, and stops when they leave; a browser without these animations plays it from the start.
  The build drops an `animation` shorthand without a name, so these rules use the long properties.
- **A script for the theme** ([`web/src/site/theme.ts`](../../../web/src/site/theme.ts), under 1 KB). The visitor
  picks light or dark; the choice is stored where the application reads it, so both open in the same theme. It is a
  classic script, loaded before the page is drawn: the other theme never flashes. The page is still complete HTML
  written at build time: without JavaScript it follows the system, and the button is hidden. CSS alone would lose the
  choice at each page, and a cookie would need nginx and the application to read it.
- **A script guides the wheel** ([`web/src/site/smooth.ts`](../../../web/src/site/smooth.ts), 1 KB compressed), with
  [Lenis](https://github.com/darkroomengineering/lenis) (MIT, 9 KB compressed with what uses it). The scenes follow the scroll, and a wheel
  moves it by jumps, which they showed; CSS has nothing for this, since `scroll-behavior` does not concern the wheel. Where the
  scenes stay in place, one move of the hand plays one step, at a fixed pace ([`steps.ts`](../../../web/src/site/steps.ts)); after
  them, the page glides. The `snap` module of Lenis waits for the end of the gesture, and `scroll-snap` has no pace: both felt stuck.
  The script comes after the page, and Lenis is not downloaded where a finger scrolls, nor for a person who asked for less
  motion. The keyboard, the scroll bar and the links go anywhere, and stop the glide. A button leaves
  the steps for the plain glide, and the browser keeps that choice. Its costs: with the steps, the wheel cannot skip one,
  and the page scrolls on the main thread, which Safari limits to 60 images per second.
- **The home page grows above 1920 by 1080**, so that a large screen shows the same composition. Its cost: the zoom of
  the browser is absorbed by that growth first. At 3840 by 2160, the text is twice as large at 400 % and not at 200 %.
- **Structured data is one graph** ([schema.org](https://schema.org), JSON-LD): the publisher, the site, the
  applications and the page, linked by identifiers; the page holds its questions, its steps and its lists. It says only what the site shows. No rating, no review, no number of users: search engines
  penalise made up ones. No search box either, since the site has none.

## Consequences

- An address with an extension that matches no file answers `404`. An unknown page still answers `200`
  with the "not found" screen of the application, and `noindex`: nginx does not know the routes of the SPA.
- A session that ended by itself leaves its cookie, which the gateway removes at logout only. Until then `/`
  opens the application, so the login page, as before this decision; `/fr` is not concerned.
- A template published without a deployment of the web client has no page. Templates are files of the
  repository today, delivered together with it.
- `llms.txt` and `llms-full.txt` follow a proposal that no major engine says it uses. They cost two files, and
  nothing relies on them.
- Google shows questions and answers, or steps, as rich results for few sites or none. They stay in the graph
  for the other readers.
- A page lists every service of the repository, while a host can connect only the ones whose
  credentials it has. A release must therefore configure all of them. Google and Spotify also keep a new
  application for declared accounts: the home page says so, and the sentence goes once they lift the limit.
- Being indexed takes more than this: the domain has to be declared in the consoles of the search
  engines, which is done by hand.

## Check it

`bash web/nginx/site-image.test.sh <image>` starts the image as production, as staging and with a bad origin,
and reads each address of the sitemap with `curl`. CI runs it on every change of the web client.
