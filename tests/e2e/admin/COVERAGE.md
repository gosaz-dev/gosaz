# Admin UI E2E Coverage Matrix

Maps every admin frontend route against core scenarios across the default Playwright suite (`tests/e2e/admin/*.spec.ts`). Empty cells (`—`) indicate current E2E coverage gaps.

| Route | Path | Happy path | Empty | 401 | 403 | 404 | 5xx | Mobile 375 | Keyboard |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **dashboard** | `/` | `workbench.spec.ts`, `list.spec.ts`, `prefix.spec.ts` | — | — | — | — | — | `mobile.spec.ts` | `workbench.spec.ts` (`Ctrl+K`) |
| **registry** | `/registry` | `workbench.spec.ts` | — | — | — | — | — | — | — |
| **activity** | `/activity` | `workbench.spec.ts` | — | — | — | — | — | — | — |
| **list** | `/$model` | `list.spec.ts`, `list-filters.spec.ts`, `crud.spec.ts`, `bulk.spec.ts`, `saved-views-export-inlines.spec.ts`, `workbench.spec.ts`, `error-states.spec.ts`, `prefix.spec.ts` | `list.spec.ts`, `crud.spec.ts` | `auth.spec.ts`, `auth-return.spec.ts` | `error-states.spec.ts`, `fields-and-permissions.spec.ts` | `error-states.spec.ts` (unknown model) | `error-states.spec.ts` (500 + Retry) | `mobile.spec.ts` | `workbench.spec.ts` (`j`/`k`/`x`/`Enter`/`Escape`) |
| **create** | `/$model/create` | `crud.spec.ts`, `fields-and-permissions.spec.ts`, `prefix.spec.ts` | — | — | — | — | — | — | — |
| **edit** | `/$model/$id` | `crud.spec.ts`, `fields-and-permissions.spec.ts`, `saved-views-export-inlines.spec.ts`, `workbench.spec.ts`, `prefix.spec.ts` | — | — | `fields-and-permissions.spec.ts` | `error-states.spec.ts` | — | — | `workbench.spec.ts` (`Ctrl+S`) |
| **view** | `/$model/$id/view` | — | — | — | — | `error-states.spec.ts` | — | — | — |
| **plugins** | `/plugins/$pluginId/pages/$pageId` | `error-states.spec.ts` (`reports/overview`, `reports/sales`) | — | — | — | — | — | — | — |
| **ext** | `/ext/$` | — | — | — | — | — | — | — | — |
| **login** | `/login` | `auth.spec.ts`, `auth-return.spec.ts` | — | `auth.spec.ts`, `auth-return.spec.ts` (bad credentials) | — | — | — | `mobile.spec.ts` | — |
| **style-guide** | `/style-guide` | — | — | — | — | — | — | — | — |
| **form-playground** | `/form-playground` | — | — | — | — | — | — | — | — |

## Notes

- **Opt-in specs (excluded from the default ecommerce run):**
  - `generated-consumers.spec.ts` runs only when `GOSAZ_CONSUMER_ARTIFACTS` is set (covers `login`, `list`, `create`, `edit` happy path on desktop and mobile 375 for generated CLI consumer apps).
  - `workbench-tour.spec.ts` runs only when `ADMIN_E2E_TOUR=1` (video walkthrough).
- **Notable gaps:**
  - Read-only detail view (`/$model/$id/view`) has no happy-path, 403, or 5xx coverage.
  - Extension routes (`/ext/$`), `/style-guide`, and `/form-playground` have no E2E coverage.
  - `dashboard`, `registry`, `activity`, and `plugins` lack empty-state, auth-expiry (`401`), permission (`403`), not-found (`404`), and server-error (`5xx`) tests.
  - Mobile 375 coverage is limited to `dashboard` (drawer), `list` (table scroll), and `login`; `create`, `edit`, `view`, `activity`, `registry`, and `plugins` are untested on phone viewports.
