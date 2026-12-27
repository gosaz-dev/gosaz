---
title: AI agent skills and llms.txt
sidebar_label: AI agent skills and llms.txt
description: How Gosaz publishes llms.txt documentation indexes and five installable Agent Skills for coding assistants building Go apps.
keywords: [gosaz ai skills, llms.txt go docs, coding agent skills go]
---

# AI agent skills and `llms.txt`

Gosaz publishes build-time Markdown indexes (`llms.txt` and `llms-full.txt`) and five task-focused Agent Skills (`agentskills.io` format) so coding agents read verified `v0.7.0` APIs instead of guessing from training data.

## `llms.txt` and `llms-full.txt`

When the documentation site builds (`npm run build` or `npm run generate-artifacts` in `docs-site/`), `docs-site/scripts/generate-site-artifacts.mjs` walks `docs-site/sidebars.js`, reads each Markdown file under `docs-site/docs/`, and writes three files into `docs-site/static/`:

- `https://gosaz-dev.github.io/gosaz/llms.txt`: a categorized Markdown index listing every sidebar page with its title, live URL, and frontmatter `description`.
- `https://gosaz-dev.github.io/gosaz/llms-full.txt`: a single Markdown file concatenating the body of every sidebar page in sidebar order, separated by HTML comments recording the source path and URL.
- `search-index.json`: the client-side search index used by the docs site.

Give your agent or docs-fetching tool `https://gosaz-dev.github.io/gosaz/llms.txt` to browse page links on demand, or `https://gosaz-dev.github.io/gosaz/llms-full.txt` when you want the full documentation in one fetch.

## Installing the user skills

The five user skills live under `skills/` in the [Gosaz repository](https://github.com/gosaz-dev/gosaz). Each skill directory contains a `SKILL.md` file, `agents/openai.yaml`, and `eval_queries.json`.

Clone the repository and copy or symlink the skill directories you need into the skills directory your agent reads:

- Claude Code reads `.claude/skills/` in your project (or `~/.claude/skills/` globally).
- OpenAI Codex reads `.agents/skills/` in your project (or `~/.agents/skills/` globally).

Copy all five user skills into a project for Claude Code:

```bash
git clone --depth 1 https://github.com/gosaz-dev/gosaz.git /tmp/gosaz
mkdir -p .claude/skills
cp -r /tmp/gosaz/skills/gosaz* .claude/skills/
```

Or symlink them into a project for Codex so pulling updates keeps the skills current:

```bash
mkdir -p .agents/skills
for skill in gosaz gosaz-data gosaz-api gosaz-admin gosaz-server; do
  ln -s /path/to/gosaz/skills/"$skill" .agents/skills/"$skill"
done
```

## What each user skill covers

- `skills/gosaz`: project scaffolding (`saz new`, `saz add`), CLI workflow, configuration, and routing to the other Gosaz skills.
- `skills/gosaz-data`: functional schema DSL, AST codegen (`saz generate`), typed `orm.Manager` and `QuerySet`, relations, transactions, filters, and migrations.
- `skills/gosaz-api`: `api.Router`, ViewSets, serializers, authentication, permissions, throttling, pagination, RFC 7807 errors, and OpenAPI.
- `skills/gosaz-admin`: `admin.Site`, `admin.Config[T]`, custom actions, object permissions, database-backed stores, and UI extensions.
- `skills/gosaz-server`: `server.NewServer`, middleware, identity (`saz auth`, `identity.SetupIdentitySystem`), health checks, operations, audit log, and deployment.

## Contributor guidance (`AGENTS.md`)

The repository root `AGENTS.md` and `.agents/skills/gosaz/` are for contributors working on the Gosaz framework repository itself. They cover repository layout, CI gate commands, framework invariants, review rules, and release procedures. Do not install `.agents/skills/gosaz/` into an end-user application; use the five `skills/gosaz*` directories instead.

## See also

- [Support contract](./status.md)
- [CLI guide](./cli.md)
- [Contributing](./contributing.md)
