# Project record

## Objective

Structure API docs into Diataxis quadrants (tutorial, how-to, reference, explanation) and check that every curl example matches the OpenAPI spec. The tool is file-only: it reads documentation and a spec, and does not use the network or the environment.

## Scope

- In scope: the `apidocs` CLI with the commands `audit`, `scaffold` and `rules`; the rule set SK054-R01 to SK054-R07; the JSON and Markdown outputs; the Lite skill; the PRO pack; the documentation and tests of these.
- Out of scope: publishing documentation sites; executing real calls to the API; any network access; any dependency or I/O beyond what an accepted decision record allows.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

The values below are filled only from measurements.

| Metric | Value |
|---|---|
| Tokens (input / output) | 834694 / 493469 |
| Hours (human) | pending measurement |
| Cost (USD) | 3.0252 |

## Factory run sk054 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4856 | 128000 | 0 | 5250 | 0.6451 |
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4856 | 112018 | 0 | 5250 | 0.5652 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 8 | 1674 | 9653 | 63173 | 0.0472 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 8 | 820 | 8715 | 64008 | 0.0364 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 12 | 5721 | 36048 | 156310 | 0.1630 |
| 2026-12-03 | fix-3 | claude-sonnet-5-5 | no | 18 | 7551 | 27365 | 220116 | 0.1660 |
| 2026-12-03 | fix-4 | claude-sonnet-5-5 | no | 16 | 3335 | 22444 | 182478 | 0.1077 |
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 5464 | 128000 | 0 | 5250 | 0.6457 |
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 5464 | 98780 | 5250 | 0 | 0.5099 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | yes | 12 | 828 | 31966 | 100451 | 0.0731 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | yes | 4 | 301 | 31069 | 1430 | 0.0637 |
| 2026-12-03 | docs | claude-haiku-5-5 | yes | 10260 | 6441 | 0 | 0 | 0.0021 |

Total: $3.0252. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
