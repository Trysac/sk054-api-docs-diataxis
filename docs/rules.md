# Rules

All rules are heuristics over headings, file names and text; each finding has severity `error`.

## SK054-R01

**What:** a page whose headings belong to more than one quadrant. **Why:** mixed pages serve no
reader well. **Fix:** split the page by quadrant. **Caveat:** quadrant keywords in headings drive
this check (for example `Getting started`, `How to`, `Reference`, `GET /path`, `Authentication`).

## SK054-R02

**What:** no page classified as tutorial. **Why:** newcomers need a guided first run. **Fix:**
add a getting-started page. **Caveat:** a page counts through its headings, or its path when its
headings are neutral.

## SK054-R03

**What:** a spec endpoint with no line naming both its method and its path on a reference page.
**Why:** every operation needs a reference entry. **Fix:** add a `## METHOD /path` section.
**Caveat:** `/users` is not satisfied by `/users/{id}`.

## SK054-R04

**What:** a fenced `curl` example whose path, method or query parameter is not in the spec.
**Why:** such examples fail for readers. **Fix:** correct the example or the spec. **Caveat:**
only fenced `curl` commands are read; server base paths are stripped; a path with a template
segment such as `/users/42` matches `/users/{id}`.

## SK054-R05

**What:** a curl example with no response code in the lines that follow it (`HTTP/1.1 201`,
`status: 200`, `Returns 200`). **Why:** readers need the expected outcome. **Fix:** show the
status. **Caveat:** the search window ends at the next example or 15 lines after the fence.

## SK054-R06

**What:** no explanation page. **Why:** authentication and limits need context, not steps.
**Fix:** add a page that explains them. **Caveat:** as for R02.

## SK054-R07

**What:** an internal Markdown link whose target does not exist in the docs tree. **Why:** broken
links lose readers. **Fix:** correct the target. **Caveat:** external schemes and pure anchors are
skipped; anchors inside a target are not verified; links in code fences are ignored.
