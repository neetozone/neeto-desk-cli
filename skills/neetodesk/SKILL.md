---
name: neetodesk
description: >
  Manage NeetoDesk helpdesk data from the command line: tickets, ticket comments and
  drafts, custom ticket fields, customers, contact forms, team members (agents), and
  agent/group/ticket/CSAT reports. Use when the user asks about support tickets, replying to or leaving an
  internal note on a ticket, creating a customer or inviting a team member, checking
  which contact forms are enabled, or pulling agent, group, survey, or ticket-volume
  reports for NeetoDesk.
---

## Prerequisites

Run `neetodesk doctor` to check authentication and connectivity.
If not authenticated, run `neetodesk login`.

## Authentication & multi-subdomain

Credentials for every logged-in subdomain are stored together in
`~/.config/neetodesk/auth.json`. A command that talks to the API picks which
subdomain to use by these rules:

- 0 subdomains authenticated → every credential-using command errors with
  "Not authenticated. Run 'neetodesk login' to authenticate.".
- 1 subdomain authenticated → that one is the implicit default; `--subdomain`
  may be omitted.
- 2+ subdomains authenticated → **`--subdomain <name>` is required** on every
  credential-using command, including `doctor`. The error lists every
  authenticated subdomain so the agent can offer a choice.

`login` / `logout` / `whoami` have dedicated behavior:

| Command | Behavior |
|---|---|
| `neetodesk login --subdomain <name>` | Adds or refreshes the entry for `<name>`. No flag → prompts for the subdomain. |
| `neetodesk logout --subdomain <name>` | Removes that one entry. |
| `neetodesk logout --all` | Removes every entry. |
| `neetodesk logout` (no flag) | Removes the only entry if exactly one is logged in; errors if multiple. |
| `neetodesk whoami` | Lists every logged-in account. Marks the entry `(default)` when exactly one. |
| `neetodesk whoami --subdomain <name>` | Shows just that one. |

## Global flags (persistent on every command)

| Flag | Purpose |
|---|---|
| `--subdomain <name>` | Select which logged-in subdomain the command targets. Required when multiple are logged in. |
| `--json` | Force JSON envelope output even on a TTY. |
| `--quiet` | Emit only the raw payload — no envelope, no breadcrumbs. For action commands (create/update), emits just the resource identifier; `delete` emits `success`. Designed for scripting. |
| `--toon` | Emit TOON (Token Optimized Output Notation). Preferred for feeding list/show/report output back to an LLM; ~30–60% fewer tokens than JSON. |

Precedence if multiple are set: `--toon` > `--quiet` > `--json` > pretty.

## Output modes & response envelope

**Pretty (default on a TTY)** — tables for arrays, key-value for objects,
breadcrumbs appended. Good for a human reading the terminal directly; not
intended for machine consumption.

**JSON envelope** (non-TTY, or `--json`):
```json
{
  "data": <resource body>,
  "breadcrumbs": [{ "label": "List", "command": "neetodesk tickets list" }],
  "pagination": {
    "current_page_number": 1,
    "total_pages": 10,
    "total_records": 250
  }
}
```
`breadcrumbs` is omitted when empty. `pagination` is present only for
paginated list commands. Use `--json` when the caller needs the pagination
metadata alongside the data (e.g. deciding whether to fetch another page).

**Quiet** (`--quiet`) — `data` contents only, no envelope. For action
commands (create/update) it prints just the resource identifier. For
`delete` it prints `success`. Use this to pipe an id into another command
or into `jq`.

**TOON** (`--toon`) — same data as JSON, re-encoded into TOON. Shape is
equivalent but whitespace/keys are compressed. This is the best default
when an agent is going to read a list, a ticket, or a report back into its
own context — it carries the same information as JSON for noticeably fewer
tokens.

### Pagination

List commands that paginate accept `--page` (1-indexed) and `--page-size`
(max 100): `tickets list`, `tickets comments list`, `team-members list`, `fields list`,
`reports agents`, and `reports groups`. The envelope's `pagination` field
always exposes `current_page_number`, `total_pages`, `total_records`.
Agents should loop by incrementing `--page` until
`current_page_number == total_pages`. `forms list` and the other report
commands (`surveys`, `tickets`, `ticket-time-series`) return their full
result in one call and do not paginate.

## Discovery

The full, always-accurate command tree (including any flags added after
this skill was built) is available as JSON:

```bash
neetodesk commands
```

Each catalog entry has `command`, `description`, optional `flags` (with
`name`, `type`, `default`, `description`, `required`), and `subcommands`.
Use this whenever a user asks about a flag or command not covered below.

## Command reference

Required flags are marked with `*`.

### Tickets

A ticket is the central helpdesk work item: a customer's request, tracked
through a status, priority, category, and an assigned agent/group. The
description given at creation is stored as the ticket's first comment.

| Command | Positional | Flags |
|---|---|---|
| `tickets list` | — | `--status` (comma-separated, e.g. `new,open`; `open` covers both `new` and `open`), `--priority` (comma-separated, e.g. `urgent,high`), `--unassigned`, `--customer-id`, `--customer-email`, `--customer-domain`, `--assignee-id`, `--assignee-email`, `--tag` (repeat; matches any), `--query` (text in the subject), `--external-id`, `--field-name` + `--field-value` (custom ticket field), `--range-type`, `--start-date`, `--end-date`, `--sort` (`created_at` or `updated_at`, default `created_at`), `--order` (`asc` or `desc`, default `desc`), `--page`, `--page-size` |
| `tickets show` | `<ticket-number>` | — |
| `tickets create` | — | `--email*` (customer email), `--subject*`, `--description*`, `--name` (customer name), `--mailbox`, `--as-agent`, `--author-email`, `--status`, `--priority` (`low`/`medium`/`high`/`urgent`), `--category`, `--agent-id`, `--group-id`, `--assignee-email`, `--group` (group name), `--tag` (repeat), `--sub-category-one`, `--sub-category-two`, `--resolution-due-date` (ISO 8601), `--field Name=Value` (repeat), `--attach` (path to a file, repeat for more than one) |
| `tickets update` | `<ticket-number>` | `--subject`, `--description`, `--status`, `--priority`, `--category`, `--agent-id`, `--group-id`, `--assignee-email`, `--group`, `--unassign`, `--remove-group`, `--tag` (replaces every tag), `--add-tag`, `--remove-tag` (repeat), `--sub-category-one`, `--sub-category-two`, `--resolution-due-date`, `--field Name=Value` (repeat), `--attach` (path to a file, repeat for more than one) (all partial — only the flags set are sent) |

`tickets list` filters combine. `--unassigned` lists tickets with no agent and
cannot be used with `--assignee-id` or `--assignee-email`. `--customer-domain
acme.com` matches every customer at that domain. `--query` matches the subject
only. `--tag` matches tickets that carry any of the given tags.
A restricted agent's `tickets list` only returns the tickets that agent may see.

**Use `--add-tag` to keep existing tags.** `tickets update --tag` replaces every
tag on the ticket, while `--add-tag` and `--remove-tag` change only the tags
named. `--tag` cannot be combined with `--add-tag` or `--remove-tag`. Tag changes
run the normal ticket-update notifications and integrations after saving. An
update that only adds or removes tags but leaves the tag list unchanged does
not send ticket-update notifications.

`tickets update` honours `--assignee-email` and `--group`; older API versions
dropped them silently. `--field Name=Value` sets a custom ticket field; the
value splits on the first `=`, and a `multi_option` field takes a
comma-separated value such as `--field Browser=Chrome,Firefox`. Valid statuses
are `new`, `open`, `waiting_on_customer`, `on_hold`, `closed`, `spam` and
`trash`; there is no `resolved` status, use `closed`. Changing the status to
`closed` can email the customer a satisfaction survey if one is configured.
Updating an already closed ticket does not trigger another close event.

Assign an agent by `--agent-id` (the team member's id) or `--assignee-email`,
and a group by `--group-id` or `--group` (name).

To clear an assignment, use `tickets update --unassign` for the assignee or
`tickets update --remove-group` for the group. These send `"agent_id": null`
and `"group_id": null`, respectively. Use both flags together to clear both.
Without a clear or assignment flag for a field, the command omits that field
from the update. Do not combine `--unassign` with `--agent-id` or
`--assignee-email`, or `--remove-group` with `--group-id` or `--group`.

For `tickets create`, use `--as-agent` to opt in to emailing the customer as
an agent. Pass `--mailbox` with the sender mailbox's email address, or omit
it to use the workspace's default mailbox. When using a workspace API key,
`--as-agent` requires `--author-email` for the authoring agent; a signed-in
agent is already identified. `--assignee-email` assigns the ticket and does
not set the author.

`--attach` uploads each file and attaches it to the ticket's first comment.
Every file is uploaded before the ticket is created, so a file that cannot be
read or uploaded fails the command and creates nothing. Files already uploaded
before the failure are left unattached and reclaimed, so re-running is safe.

`tickets update --attach` adds files to the ticket's first comment too, beside
the ones already there. A ticket with no first comment cannot take files that
way: the command fails with `This ticket has no opening message to attach a
file to.` Retry it as `tickets comments create --attach` when you see that.

`tickets list` returns newest first by default, matching the neeto-desk web
UI. Pass `--sort updated_at` to order by last activity, or `--order asc` for
oldest first.

`--field-name` and `--field-value` filter on a custom ticket field and must be
passed together; the command fails locally if only one is set, and the API
returns 404 when no custom ticket field carries that name (matched
case-insensitively). For a `multi_option` field, pass the options as one
comma-separated value, as in `--field-value Chrome,Firefox`.

`--range-type`, `--start-date` and `--end-date` filter on when the ticket was
created, and behave as they do on the `reports` commands: a named range (`last_7_days`,
`last_30_days`, `last_24_hours`, `this_week`, `last_week`, `this_month`, `last_month`,
`this_quarter`, `last_quarter`, `this_year`, `last_year` or `all_time`) on its own, or `custom` with both
dates in `YYYY-MM-DD`.

### Ticket comments

Comments are replies and internal notes. A `reply` is visible to the customer;
a `note` is not, but it can still reach the workspace's integrations.

| Command | Positional | Flags |
|---|---|---|
| `tickets comments list` | `<ticket-number>` | `--page`, `--page-size` |
| `tickets comments show` | `<ticket-number> <comment-id>` | — |
| `tickets comments create` | `<ticket-number>` | `--content*` (HTML), `--comment-type` (`reply` or `note`, default `reply`), `--author-email` (used with an API key; a signed-in session always writes as you), `--send-email` (send the reply), `--cc` (repeat for each address) or `--no-cc`, `--attach` (path to a file, repeat for more than one) |

- **Send an agent reply with `--send-email`.** It runs the same automation
  rules and webhooks as a web reply, appears live, and reaches the ticket's
  Slack thread and Zapier when configured. NeetoDesk appends the agent's
  signature if enabled and not already at the end. Replies on tickets from
  WhatsApp or Twitter go to the original channel when its integration is
  connected; tickets only labeled as WhatsApp or Twitter still use email.
- **Choose who to copy on a sent agent reply.** Omit both Cc flags to use the
  ticket's existing Cc list without changing it. Repeat `--cc` to replace the
  saved list with the deliverable addresses you specify. Use `--no-cc` to copy
  nobody and clear the saved list for future replies. Both options require
  `--send-email` on a reply, and you cannot combine them.
- **Save without sending.** A reply without `--send-email` appears live and
  can reach Slack and Zapier, but doesn't email ticket followers or trigger
  reply automation or webhooks. Internal notes follow the same rules except
  that mentioned workspace members can receive email. `--send-email` has no
  effect on a note.

### Attachments

| Command | Positional | Flags |
|---|---|---|
| `attachments upload` | `<file>` | — |

`attachments upload` uploads one file and prints its `signed_id`, for when the
file has to be attached by a later call rather than in the same step. Pass that
id as `attachments` when creating or updating a ticket, or creating a comment or
draft, through the API. Use `--attach` instead to upload and attach in one step.

Attaching a file applies a 10 MB ceiling, which is lower than the 50 MB upload
ceiling, so a file between the two uploads and is then refused. Check the size
on disk before you attach anything: over 10 MB, say so rather than spending the
upload, and over 50 MB it is refused outright.

A `signed_id` is only accepted in the workspace that uploaded it, and a file
that is never attached to anything is reclaimed.

### Ticket drafts

`tickets drafts create --attach` keeps files on the draft until it is sent.

**Drafts replace, tickets append.** `--attach` on a draft replaces every file
the draft already held, so pass the full set you want to end up with. Leave the
flag off entirely to keep the existing files while changing only the text. This
is the opposite of `tickets update --attach`, which adds to what is there.

A draft is an unsent reply or note. A ticket holds at most one draft per
comment type — creating a new one for the same type replaces the previous
draft. There is no command to read a draft back; it surfaces to the agent
in the NeetoDesk UI. If a reply draft already ends with the agent's saved
signature, NeetoDesk does not append it again.

| Command | Positional | Flags |
|---|---|---|
| `tickets drafts create` | `<ticket-number>` | `--content*` (HTML), `--comment-type` (`reply` or `note`, default `reply`), `--author-email` (agent the draft is written as), `--attach` (path to a file, repeat for more than one) |

### Customers

Customers are the people who raise tickets. `list`, `show`, and `create` are
supported; there is no `update` or `delete` yet. `customers list --email`
filters to one exact address, which is the quickest way to turn an email into
a customer id. `customers create` normalizes language names or codes (for
example, `French` or `fr`) and recognized time zones such as `America/New_York`.

| Command | Positional | Flags |
|---|---|---|
| `customers list` | — | `--email` (filter by exact email), `--page`, `--page-size` |
| `customers show` | `<id>` | — |
| `customers create` | — | `--email*` (repeat for more than one; the first is primary), `--first-name`, `--last-name`, `--phone` (repeat), `--link` (repeat), `--language` (preferred language), `--time-zone` (e.g. `America/New_York`), `--description`, `--company-id` |

### Ticket fields

Custom ticket fields are extra data a workspace collects on each ticket.
Set their values on a ticket with `tickets create --field` or `tickets update --field`.
When signed in as an agent, `fields list` and `fields show` only expose fields
that the agent's role can see.

| Command | Positional | Flags |
|---|---|---|
| `fields list` | — | `--state` (`active` or `inactive`), `--page`, `--page-size` |
| `fields show` | `<id>` | — |
| `fields create` | — | `--name*`, `--kind*` (`text`, `textarea`, `integer`, `decimal`, `date`, `checkbox`, `single_option`, `multi_option`), `--option` (option label, repeat), `--state`, `--required`, `--required-when-submitting-form`, `--required-when-closing`, `--display-order`, `--placeholder-slug` |
| `fields update` | `<id>` | `--name`, `--state`, `--required`, `--required-when-submitting-form`, `--required-when-closing`, `--display-order`, `--placeholder-slug`, `--add-option` (label, repeat), `--rename-option` (`id=Label`, repeat), `--remove-option` (option id, repeat) (all partial) |
| `fields delete` | `<id>` | — |

The boolean flags are sent only when you pass them, so omitting one leaves the
current value alone.

### Team members

Team members are the workspace's agents and admins. A signed-in member needs
**Manage roles** to grant a role other than Agent when inviting or updating a
member. **Manage members** alone is not enough; a denied role grant returns 403.
The **Manage roles** check does not apply to workspace API keys.

`team-members list` returns newest first by default, matching the neeto-desk
web UI. Pass `--sort email` or `--sort last_name` to list them alphabetically,
or `--order asc` for oldest first.

| Command | Positional | Flags |
|---|---|---|
| `team-members list` | — | `--email` (filter), `--sort` (`created_at`, `updated_at`, `email`, `first_name` or `last_name`, default `created_at`), `--order` (`asc` or `desc`, default `desc`), `--page`, `--page-size` |
| `team-members show` | `<id>` | — |
| `team-members create` | — | `--email*` (repeat the flag for multiple invitees), `--role*` (e.g. `agent`, `admin`), `--send-invitation-email` (bool, default `true`) |
| `team-members update` | `<id>` | `--email`, `--first-name`, `--last-name`, `--role`, `--time-zone` (all partial) |
| `team-members delete` | `<id>` | — |

### Forms

| Command | Positional | Flags |
|---|---|---|
| `forms list` | — | — |

Lists the workspace's currently enabled contact forms — the web forms
customers use to raise a ticket. Disabled forms are omitted.

### Reports

Reports aggregate ticket, agent, group, and survey metrics over a date
range. `--range-type` accepts `last_7_days`, `last_30_days`, `last_24_hours`,
`this_week`, `last_week`, `this_month`, `last_month`, `this_quarter`,
`last_quarter`, `this_year`, `last_year`, `all_time` or `custom`;
pass `custom` together with `--start-date` and `--end-date` (`YYYY-MM-DD`)
for an exact window. Omitting all three flags uses NeetoDesk's own default
range. Each metric row carries `present`, `previous` and `change_percentage`.
A restricted agent's reports cover only the tickets that agent may see.

| Command | Positional | Flags | What it returns |
|---|---|---|---|
| `reports agents` | — | `--range-type`, `--start-date`, `--end-date`, `--page`, `--page-size` | One row per agent: tickets handled, response/resolution times, and similar performance metrics for the period. |
| `reports groups` | — | `--range-type`, `--start-date`, `--end-date`, `--page`, `--page-size` | The same performance metrics rolled up per group/team instead of per agent. |
| `reports surveys` | — | `--range-type`, `--start-date`, `--end-date` | Customer satisfaction (CSAT) survey results for the period. |
| `reports tickets` | — | `--range-type`, `--start-date`, `--end-date` | Ticket status counts for the period versus the prior period, with the percentage change per status. |
| `reports ticket-time-series` | — | `--range-type`, `--start-date`, `--end-date` | Day-by-day ticket creation and closure counts across the period, suitable for charting a trend. |

## Diagnostics, shell setup & IDE setup

| Command | Purpose |
|---|---|
| `doctor` | Auth check + API reachability + version. Uses `--subdomain` when multiple are logged in. |
| `version` | Print CLI version / commit / build date. |
| `commands` | Emit the full command/flag catalog as JSON. |
| `completion bash` / `zsh` / `fish` / `powershell` | Install shell tab-completion for `neetodesk`. Pass `--print` to print the script instead of installing it. |
| `setup claude` | Install the NeetoDesk plugin into Claude Code (`plugin.json`, hooks, this SKILL.md). |
| `setup cursor` / `windsurf` / `copilot` / `gemini` / `codex` | Write NeetoDesk rule files into the current project directory; re-run after an upgrade to refresh them. |
| `update` | Update the CLI to the latest version (auto-detects brew / shell / PowerShell install). |

## Environment variable override

Set `NEETODESK_BASE_URL` to point the CLI at a staging or local server:

```bash
export NEETODESK_BASE_URL=http://acme.lvh.me:8980
neetodesk login --subdomain acme
```

## Common workflows

### Authenticate into a subdomain and confirm access
```bash
neetodesk login --subdomain acme
neetodesk doctor
neetodesk whoami
```

### Create a ticket, then reply to it
```bash
neetodesk tickets create \
  --email customer@example.com --name "Jane Doe" \
  --subject "Cannot reset password" \
  --description "Reset link in the email 404s." \
  --priority high --quiet
# → prints the new ticket id

neetodesk tickets comments create 137 \
  --content "<p>Thanks for reporting this — looking into it now.</p>" \
  --comment-type reply --send-email
```

### Send a reply and clear the ticket's Cc list
```bash
neetodesk tickets comments create 137 \
  --content "<p>Here is an update on your request.</p>" \
  --send-email --no-cc
```

Use this only when you intend to clear the ticket's saved Cc list as well as
send this reply without Cc recipients.

### Attach a screenshot to a ticket and to a reply
```bash
neetodesk tickets create \
  --email customer@example.com \
  --subject "Printer is jammed" \
  --description "Photo attached." \
  --attach ~/Desktop/printer.png --attach ~/Desktop/error-log.txt

neetodesk tickets comments create 137 \
  --content "<p>Here is the replacement part.</p>" \
  --attach ~/Desktop/part-diagram.pdf --send-email
```

### Upload a file now and attach it later
```bash
SIGNED_ID=$(neetodesk attachments upload ~/Desktop/printer.png --quiet)
```

### Leave an internal note without notifying the customer
```bash
neetodesk tickets comments create 137 \
  --content "Escalated to engineering, see INFRA-482." \
  --comment-type note
```

### Draft a reply before sending it
```bash
neetodesk tickets drafts create 137 \
  --content "<p>Draft: refund has been processed.</p>" \
  --author-email agent@acme.com
```

### Triage open tickets and page through the list
```bash
neetodesk tickets list --status open --unassigned --page-size 50 --toon
# repeat with --page 2, --page 3, ... until current_page_number == total_pages
```

### Find one customer's tickets from the last month
```bash
neetodesk tickets list \
  --customer-email customer@acme.com --range-type last_30_days --toon
```

### Close tickets after a fix ships
```bash
neetodesk tickets update 1042 --status closed
```

### Tag without losing existing tags
```bash
neetodesk tickets update 1042 --add-tag billing
```

### Find a customer's company tickets
```bash
neetodesk tickets list --customer-domain acme.com --status open --toon
```

### Find tickets by a custom field value
```bash
neetodesk tickets list --field-name Browser --field-value Chrome --toon
```

### Reassign and re-prioritize a ticket
```bash
neetodesk tickets update 137 \
  --assignee-email agent@acme.com --priority urgent --status open
```

### Clear a ticket's assignee and group
```bash
neetodesk tickets update 137 --unassign --remove-group
```

### Invite a new agent
```bash
neetodesk team-members create \
  --email new.agent@acme.com --role agent
```

### Pull last month's agent performance report
```bash
neetodesk reports agents --range-type last_30_days --toon
```

### Check ticket volume trends for a custom window
```bash
neetodesk reports ticket-time-series \
  --range-type custom --start-date 2026-08-01 --end-date 2026-08-31 --toon
```

### See which contact forms are live before pointing a customer at one
```bash
neetodesk forms list
```

## Error surface

Every command exits non-zero on failure and writes a single-line message to
stderr. Common errors the agent should expect:

- `Not authenticated. Run 'neetodesk login' to authenticate.` — empty credential store.
- `Multiple subdomains authenticated (acme, beta); specify --subdomain.` — pick one.
- `Not authenticated for "foo". Authenticated subdomains: acme, beta.` — bad `--subdomain`.
- `required flag(s) "xxx" not set` (from cobra) — missing required flag.
- API errors come through with the server's message body; inspect the
  JSON envelope (or the `--quiet` payload) for `error` / `errors` / `notice`
  keys and any suggestions the API returns.

## Conventions

- Dates: `YYYY-MM-DD`. Time zones: IANA names (`America/New_York`).
- Comment/draft content is HTML, not plain text or Markdown.
- Tickets carry two identifiers, both returned on every ticket response: the
  `number` field, a short per-workspace integer, and the `id` field, a
  36-character UUID. Every ticket command accepts either — `show`, `update`,
  `comments list`/`show`/`create` and `drafts create`. Prefer `number`: it is
  what the neeto-desk web URL shows, it is far harder to mistype, and it costs
  a fraction of the tokens the UUID does.
- Comments, team members and customers have no short number. Address them by
  the `id` field returned in their `show`/`list`/`create` response.
- For any flag or field not covered above, `neetodesk commands` is
  authoritative.
