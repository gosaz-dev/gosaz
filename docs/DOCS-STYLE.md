# Documentation Style Guide

Every documentation page in `docs-site/docs/`, `docs/`, `skills/` and repo Markdown files follows this guide.

## Core rules

1. Back every claim with code. Every capability, flag, default, command, type, function and behavior a page describes must exist in the repository at the time of writing. If you cannot point to a source file and line, cut the claim or put it on the roadmap page. Never write "coming soon" outside the roadmap.
2. Write like a maintainer explaining the project to a colleague. Be plain, specific and direct. State limits where the reader will hit them, and skip marketing copy.

## Voice

- Use second person ("you"). Use "we" only for project decisions ("We chose functional builders because...").
- Use present tense and active voice, and name the actor: "`saz migrate` applies pending migrations", not "pending migrations will be applied".
- Use sentence-case headings ("Define a model", not "Defining Models"). Use task-shaped headings in guides and noun headings in reference pages.
- Vary sentence length. Avoid three same-length sentences in a row.
- Back opinions with a concrete reason, and state when Gosaz is the wrong tool.
- Do not use exclamation marks or emoji anywhere in docs.

## Banned words and phrases

Cut these words or replace them with the concrete fact. Exceptions: quoted text and code identifiers.

| Avoid | Use instead |
| --- | --- |
| delve, deep dive, unpack, dive in <!-- check-style: ok --> | read, look at, explain, or cut |
| robust, comprehensive, powerful, rich, flexible, extensible <!-- check-style: ok --> | the actual behavior ("retries three times", "takes a custom `Renderer`") |
| seamless(ly), effortless(ly), frictionless, out of the box <!-- check-style: ok --> | how the pieces connect ("uses the same `*sql.DB`") |
| leverage, utilize, harness, facilitate <!-- check-style: ok --> | use, call, build on, let |
| crucial, pivotal, vital, essential, key (as filler adjective) <!-- check-style: ok --> | required, or the consequence ("without it, X fails") |
| landscape, tapestry, ecosystem (as filler), realm, journey <!-- check-style: ok --> | cut |
| showcase, underscore, foster, bolster, enhance, elevate, empower, supercharge, unlock <!-- check-style: ok --> | show, add, improve, support, let |
| blazing fast, lightning fast, production-ready, enterprise-grade, battle-tested, cutting-edge, best-in-class <!-- check-style: ok --> | a measured number with a source, or cut; Gosaz is pre-1.0 |
| simply, just, easily, straightforward, effortlessly <!-- check-style: ok --> | cut ("Run `saz migrate`") |
| it's worth noting, note that, importantly, notably, it's important to <!-- check-style: ok --> | cut and state the fact |
| In this guide we will explore, Let's, Below you'll find, In conclusion, In summary, To sum up <!-- check-style: ok --> | start with the task; end on the last step or a "Next" link |
| Whether you're A or B <!-- check-style: ok --> | cut; the reader is a Go developer |
| serves as, stands as, acts as <!-- check-style: ok --> | is |
| allows you to, enables you to, provides the ability to <!-- check-style: ok --> | lets you, or the verb ("`Filter` narrows...") |
| a wide range of, a variety of, various, numerous <!-- check-style: ok --> | the count or the explicit list |
| trailing `-ing` filler clauses (`, ensuring ...`, `, enabling ...`) <!-- check-style: ok --> | split into a sentence that names the actor |

## Banned structures

- Contrast clichés ("Not X, but Y", "not just X, but also Y"): state Y directly. <!-- check-style: ok -->
- Reflexive groups of three ("fast, safe, and simple"): list what is actually there.
- Bold lead-ins on bullets (`- **Fast:** ...`): allowed only in reference lists when the lead-in is a code identifier or flag, using code formatting (`` - `--dry-run`: ... ``), not bold.
- Em dashes: use a period, comma, colon or parentheses. Use en dashes only in numeric ranges.
- Emoji in headings, bullets, tables or prose.
- Headings on every paragraph: a section needs at least two paragraphs or a code block with explanation.
- Headings restated by the first sentence ("## Models / Models are...").
- Closing summaries that repeat the page. End on content or a "See also" / "Next" list.
- Feature grids with adjective titles and "Why Gosaz?" pitch sections.
- Tables used for prose instead of lookups (flags, options, status matrices, type mappings).
- More than one or two `:::note` or `:::warning` admonitions per page.
- More than three badges in `README.md` (functional only: CI, Go Reference, license).
- Colon-subtitle titles ("Gosaz: The ...") and fake candor ("Let's be honest").

## Page anatomy (`docs-site/docs/`)

- Frontmatter: include `title` (sentence case) and `description` (one factual sentence; it becomes the meta description and `llms.txt` summary). Omit `sidebar_position`; the sidebar is maintained in `docs-site/sidebars.js`.
- Repo-root Markdown files (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/*.md`, `examples/*/README.md`, `tests/README.md`) take no frontmatter and link to the site with absolute URLs under `https://gosaz-dev.github.io/gosaz/docs/` (no trailing slash).
- Opening: one to three sentences on what the page covers and when you need it.
- Prerequisites: list them before the first command when applicable.
- Code first, then explanation. Tutorials use complete files with a path title (` ```go title="app/catalog/models.go" `). Guides and reference pages can use fragments.
- Stability: experimental or partial capabilities get one inline warning linking to the status page.
- Ending: end with a short "Next" or "See also" list (two to four links), not a summary.
- Follow Diátaxis: keep each page focused on one mode (tutorial, how-to, explanation or reference).

## Code samples and testing

- Use real package paths (`github.com/gosaz-dev/gosaz/...`), real identifiers and real CLI flags verified against the source.
- Use realistic, boring names (`catalog`, `Product`, `Order`, `price`), not `foo` or `MyAwesomeApp`.
- Skip comments that narrate the next line. Comment why, or omit the comment.
- Omit `$` prompts in shell blocks unless command output is mixed into the same block.
- Keep published samples compiled and tested:
  - `tests/docsamples/docsamples_test.go` extracts and compiles samples from `docs-site/docs/` by path and heading or anchor. Update its table whenever you rename a page or anchored heading.
  - `codegen/docs_code_samples_test.go` extracts and runs model and typed-query samples from `README.md` and `docs-site/docs/`.

Run the sample tests after editing Go snippets:

```bash
go test ./codegen/ -run TestPublished
(cd tests && go test ./docsamples/...)
```

## Over-correction guard

Do not degrade clarity to dodge a word list. Technical terms such as "primary key", "map key", "ensure" in a precise contract ("`Clean` must ensure..."), or a literal type name remain fine. Write plainly and specifically; do not add slang or artificial short sentences.

## Running the checks

Run the style linter from anywhere in the repository; it changes to the repo root automatically and accepts paths relative to the repo root:

```bash
bash docs-site/scripts/check-style.sh
bash docs-site/scripts/check-style.sh docs-site/docs/models.md docs/ARCHITECTURE.md
```

The script exits 0 when no rules match and 1 when it finds hits. If a technical line must quote a flagged word (such as in a style guide), add `<!-- check-style: ok -->` on that line.

Before opening a pull request that edits docs, also verify links and the site build:

```bash
go run ./internal/tools/doclinks -root .
cd docs-site && npm ci && npm run build
```
