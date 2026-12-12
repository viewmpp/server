Measurement
===========

What the service counts, why, and the thresholds the roadmap decisions wait on.

Every event is a daily total: one row per day and name in `event_counts`, with
no address, account or file name attached. `events.Recorder` keeps the totals
in memory and flushes them every minute, so a restart loses at most the last
minute.

Events
------

### Counted by the server

| Name | When |
|---|---|
| `upload_ok` | A file was read and the plan sent to the browser |
| `upload_from:<page>` | The same upload, by the page it started on: `/`, a landing slug, `/projects`, or `other` |
| `upload_format:<ext>` | The same upload, by normalised file extension: `mpp`, `xer`, `xml`, `mpx`, `mpd`, `gan`, `pp`, or `other` |
| `upload_rejected` | The parser could not read the file |
| `upload_too_large` | The file was over the upload limit |
| `upload_interrupted` | The browser stopped sending before the whole file arrived |
| `export_xlsx` | A workbook was sent from `/api/v1/xlsx` (viewer and `/mpp-to-excel`) |
| `export_saved` | A workbook was sent from `/p/{id}/xlsx` |
| `export_too_large` | A plan was over the contract limits on export |
| `save_too_large` | A plan was over the contract limits on save |
| `save_limit` | A free account was full |
| `share_created` | A private plan got a link |
| `share_open` | A shared plan was opened by someone other than its owner |
| `share_limit` | A free account tried to share past its limit |
| `share_page_from_link` | `/share-a-project-plan` was reached from a shared plan |
| `feedback_sent` | A one-line note was submitted via `POST /api/v1/feedback` (stored in the `feedback` table) |
| `example_open` | An example plan was opened |
| `compare_run` | Two versions were compared and the report was sent. A re-run after "Swap versions" is sent with `repeat=1` and not counted. Reports opened from the "What changed" banner of an updated link are counted |
| `compare_example` | The sample pair on `/schedule-comparison` was opened. Kept out of `compare_run`, which counts only schedules someone brought |
| `export_lookahead` | A lookahead workbook was sent, from the viewer or from a saved plan's link. Counted instead of `export_xlsx` or `export_saved` |
| `export_report` | The server sent the Excel report for a working file from `/api/v1/report`. Each export requires Pro. A person can export several times. |
| `export_report_example` | The server sent a free sample workbook from `/api/v1/examples/{name}/report`. This counts separately from reports on working files. |
| `export_pdf:<paper>` | A PDF of the chart was sent from the viewer; `a4`, `a3`, `letter` or `tabloid`. A4 and Letter are free for everyone; A3 and Tabloid require Pro since December 2026 |
| `compare_export` | A Pro user downloaded the change report workbook |
| `version_uploaded` | An owner uploaded a new version to an existing link. The figure the living link bet is judged by |
| `upload_for_version` | The file for that new version was uploaded and parsed; it is not counted as an opened plan |
| `upload_for_compare` | A file was uploaded with `store=no` to be compared; it is not counted in `upload_ok` or `upload_from` |
| `trial_start` | The free trial started. The trial was removed in December 2026 when the 7-day pass came in; no new counts arrive |
| `trial_reminder_sent` | The email the day before a trial or early access ends went out |
| `checkout_start:<plan>` | A signed-in buyer opened the Paddle checkout page; `pass`, `monthly` or `yearly`. A confirmed email is no longer needed to get there |
| `pass_purchased` | A 7-day pass was paid for and Pro was extended. Repeated deliveries are not counted |
| `billing:<event>` | A Paddle webhook changed a subscription: `subscription.created`, `subscription.updated`, `subscription.canceled` and the rest. Repeats and late deliveries are not counted. Counts from before the switch carry the old Lemon Squeezy names (`subscription_created`) |

### Report funnel

For uploads and exports, the server counts a successful transfer after it
writes the full response without an error. Whether the recipient opened
or saved the document remains unknown.

Use the following counters together for the period after the release.
They exclude requests the visitor tracker recognises as internal or automated.
They count each action, including repeated actions by the same person.

| Event | Action |
| --- | --- |
| `external:upload_ok` | The server returned an uploaded plan. Comparison and version uploads have separate counters. |
| `external:paywall_shown:report` | The viewer showed the Excel Report offer. |
| `external:paywall_click:report` | Someone clicked the offer. Checking access again does not count as a new click. |
| `external:export_report` | The server sent an Excel Report for a working file. Sample reports are excluded. |

The original counters include these actions. Adding both sets double-counts
traffic. Historical totals cannot be split retrospectively. A report can
also come from a saved plan, so the daily counts cannot identify the buyers
who uploaded a file or show which offer prompted a payment.

### Primary metric for the February 2027 review

Use **net first-purchase revenue per 100 successful external uploads**.
For the [February review](weekly-brief-strategy.md), use the first six full
weeks after release, with the same UTC boundaries for both data sources.
If the period is shorter, label the result provisional.

1. Sum `external:upload_ok` over the period, including repeated uploads.
2. From live Paddle records, include only customers whose first successful
   purchase occurred in that period. Take that one payment per customer in
   USD, net of sales tax, fees and refunds. Count an annual purchase in full.
3. Multiply the proceeds by 100 and divide by uploads. Leave the ratio
   undefined for zero uploads. Show the dates, upload count, buyer count,
   proceeds and reconciliation date next to the ratio.

The sample download counts as `export_report_example`. It contributes
neither a working-file upload nor an `external:export_report`.

### Visitors

Everything above counts actions. These count people, or as close as the server
gets without an analytics cookie.

| Name | When |
|---|---|
| `visitors` | A different visitor got a page that day: a `GET` outside `/api/` answered `200` with HTML |
| `visitors_upload` | A different visitor had a file read that day, for any purpose: opening, comparing or a new version |
| `visitors_export` | A different visitor downloaded an export that day: Excel, lookahead, PDF or the change report, from the viewer or a saved link |
| `ref:<source>` | Where the visitor came from, counted with their first page of the day only |

**How a visitor is told apart.** `visit.Tracker` hashes the client address and
the User-Agent with a salt from `crypto/rand`. The salt and the sets of hashes
live in memory only and are replaced at midnight UTC, so two days cannot be
linked and nothing about the visitor reaches the database. A restart starts a
new salt too: a visitor seen before and after a restart on the same day is
counted twice. Deploys are rare enough for that to stay noise.

**Sources.** `utm_source` wins over the Referer. The host is matched against a
short list in `visit.go`:

- `google`, `bing`, `duckduckgo`, `yandex`;
- `chatgpt`, `perplexity`, `copilot`, `gemini`, `claude`;
- `reddit`, `linkedin`, `x`, `facebook`, `github`.

Anything else is `other`, and no Referer at all is `direct`. A Referer from
our own host is not a source and is not counted. Many AI assistants send no
Referer, so `ref:direct` holds some of their visits; ChatGPT adds
`utm_source=chatgpt.com` to its links, which is why the tag is read first.

**What is left out.**

- Bots: an empty User-Agent, or one with a mark like `bot`, `crawl`, `curl`,
  `headless` or `preview` (the list is `botMarks`). Headless test browsers fall
  out here too.
- Our own visits. Accounts in `INTERNAL_USER_IDS` are skipped, and the first
  request after one signs in sets `mpp_internal=1` for a year. Every later
  visit from that browser is skipped, signed in or not. To mark a new browser,
  sign in there once.

**Reading them.** `visitors_upload / visitors` is the share of visitors who
tried the product, and `visitors_export / visitors_upload` the share who took
something away. The older ratios divide by actions, so one person exporting
five times weighs five times. The `ref:*` counts add up to `visitors`, minus
visitors whose first page came from our own host.

Counts start on the day this release went live. Before that day there is
nothing to compare with.

### Sent by the browser

The viewer sends these to `POST /api/v1/signals?name=...`. The endpoint
counts only names on the list in `events.FromViewer`; anything else is a 404
and is not counted. It sits behind `fromApp` and the read limiter.

| Name | When |
|---|---|
| `wish_pdf:<viewer>` | The "PDF · soon" button was clicked. The button is gone since the real export shipped in November 2026; no new counts arrive |
| `wish_xlsx_report:<viewer>` | The "Excel report · soon" button was clicked. The button is gone since the report shipped in December 2026; no new counts arrive |
| `export_asked` | The question after an export was shown |
| `export_purpose:<answer>` | It was answered: `share`, `import`, `analyze`, `print` or `other` |
| `compare_open:<viewer>` | The Compare button was pressed (opening its menu counts, closing it does not) |
| `compare_from:<source>` | The second version came from a `file` on the computer or a saved `project`, or both came through the two drop zones of `/schedule-comparison` (`page`) |
| `lookahead_on:<weeks>` | Someone picked a lookahead of `2`, `3` or `6` weeks from the Filter menu. A lookahead switched on by `/lookahead-schedule` or a `?lookahead=` link is not counted here; those arrive as uploads from that page or example opens |
| `version_changes_open:<viewer>` | "What changed" was pressed on an updated link; `shared` means a recipient, not the owner |
| `compare_export_locked:<viewer>` | Someone without Pro pressed "Export to Excel" in the report and was shown the Pro dialog |
| `paywall_shown:<feature>` | The offer was shown for a paid export: `pdf_large` (A3 or Tabloid picked in the PDF dialog, once per opening), `lookahead`, `compare` or `report` |
| `paywall_click:<feature>` | Someone pressed the offer button. The browser may still block or close the new tab. |
| `shared_open_own` | A recipient on a shared plan clicked the permanent "Shared with ViewMPP · Open your own .mpp or .xer" badge |

The compare funnel reads, in order:

1. `compare_open`
2. `compare_from`
3. `compare_run`
4. `compare_export` or `compare_export_locked`

The change report is the first feature behind Pro that people can actually use.
During early access Pro costs nothing, so `compare_export_locked` measures the
wish for a paid feature before billing exists. Compare it with the turns to Pro
on the account page that follow it.

`compare_from:project` is the count the version-history decision waits on. If
people often compare two plans they saved, they already keep versions with us.

Until `upload_for_compare` existed, every comparison file also counted as
`upload_ok` and `upload_from:<page>`. Totals of opened plans from the release
of the compare button up to that fix are slightly high.

`<viewer>` says where the button was pressed:

- `owner`: the owner's saved plan;
- `shared`: a shared plan opened by someone else;
- `file`: a file opened without saving, including `/mpp-to-excel`;
- `example`: an example plan.

The difference between `owner` and `shared` is the point: a paid feature for
senders and one for recipients lead to different plans.

### What the browser-side counts can and cannot say

- **One vote per browser.** A vote is sent on the first click of each button
  only, remembered in `mpp-wish-voted`. The dialog still opens on every click.
- **At most three asks per browser.** The question opens as a dialog after an
  export, at most once per page load. Anonymous full-plan downloads on
  `/mpp-to-excel` show the report sample instead. They consume no survey skip.
  - An answer ends it for good.
  - A skip (the Skip link or Esc) means "not now": it is asked again on a later
    page load, until the third skip.
  - `mpp-export-asked` holds `answered` or the number of skips.
- **Skip is visible on purpose.** Without a visible way out, some people pick
  any answer just to close the dialog, and that spoils the data.
- **Browsers, not people.** Two computers count twice, and a cleared browser
  counts again.
- **`export_asked` counts showings, not browsers.** One browser can add up to
  three, and a tab closed with the dialog open adds one more without using up
  a skip.
  - `export_purpose:* / export_asked` is the answer rate per showing.
  - The sum of `export_purpose:*` is the number of browsers that answered,
    since each answers once. That sum is what the thresholds below are about.
- **Blocked storage forgets everything.** In a browser with blocked storage,
  each page load can vote again, and the question comes back after every page
  load however it was answered.

Fake doors
----------

The "soon" buttons are fake doors: the features do not exist. A click
opens a dialog that says so and counts as a vote. The label says "soon" up
front, so nobody clicks expecting a download.

None is left. The PDF door came out in November 2026 when the export itself
shipped, and the Excel report door in December 2026 when the report shipped as
part of Pro. Search demand decided it, not the votes: Keyword Planner
showed two clusters of 100 to 1,000 searches a month for MPP to PDF, against a
single vote in the viewer over thirty days.

- **What is being tested.** Only whether the feature is wanted at all. The
  buttons deliberately do not say Pro: whether a PDF can be paid for depends
  on the `/mpp-to-pdf` question in landing-strategy §9, and that is decided
  only if the demand is there.
- **When they come out.** Remove a button once its decision is made, either
  way. A door left up for months stops being honest.
- **Votes from the first release are skewed.** The release of 12 November 2026
  put both buttons in a toolbar that did not wrap. Measured in a browser, the
  row was wider than the space for it:

  | Viewport | Too wide by |
  |---|---|
  | 1366 px | 328 px |
  | 1024 px | 670 px |
  | 390 px | 147 px |

  At 1366, the most common laptop width, "PDF" was cut in half and "Excel
  report" was off screen. Votes until the toolbar fix went live came mostly
  from wide screens and favour PDF. Count both buttons from the day the fix was
  deployed, and do not compare them on the earlier days.

Thresholds
----------

The same thresholds apply separately to each button's votes (all `<viewer>`
values together) and to the answers to the question after an export.

| Votes or answers | What to do |
|---|---|
| 10–19 | Look for patterns, build nothing large |
| 20–29 | Check the popular scenarios in conversations with users |
| 30–49 | With clear interest, build a small MVP |
| 50–99 | With confirmed demand, invest in the full feature |
| 100+ | Use the distribution of answers for more confident prioritisation |

These are practical guides, not statistical guarantees.

Reading the counts
------------------

The last 30 days, one row per day and name:

```bash
docker compose exec server wget -q -O - http://127.0.0.1:6060/events
```

The thresholds are about totals, which can need more than 30 days. The table
keeps every day, so sum it in Postgres:

```bash
docker compose exec server-db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "
  SELECT name, sum(total) FROM event_counts
  WHERE day >= '\''2026-11-12'\''
  GROUP BY name ORDER BY name"'
```

Set the date to the day the release that added the counts went live.

To read one-line feedback notes submitted from the comparison dialog:

```bash
docker compose exec server-db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "
  SELECT created_at, source, message FROM feedback
  ORDER BY id DESC LIMIT 50"'
```
