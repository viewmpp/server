Deploy
======

One Ubuntu VPS running Docker Compose. Caddy terminates TLS and is the only
container that publishes ports. Deploys are `git pull` plus `docker compose up`
on the host - no registry, no CI, no artifacts shipped from your machine.

Shape
-----

Caddy is the only container that publishes ports. It terminates TLS on 80 and 443
and proxies to `server:4000`. The server talks to `parser:8080` and to
`server-db:5432`, both of which live on the compose network with no `ports:` entry
at all, so there is nothing to reach even from the host's own loopback.

Files
-----

```
docker-compose.yaml         base: postgres, migrate, parser, server
docker-compose.dev.yaml     override: loopback ports for host development
docker-compose.prod.yaml    override: caddy
remote/production/Caddyfile mounted read-only into the caddy container
remote/setup/init.sh        one-time provisioning of a fresh server
remote/production/viewmpp-backup.service   nightly database backup
remote/production/viewmpp-backup.timer     schedule for it
remote/production/sshd-viewmpp.conf        ssh accepts keys only
remote/production/fail2ban-viewmpp.local   bans addresses that keep failing at ssh
remote/production/journald-viewmpp.conf    caps the journal at 500 MB
remote/workstation/pull-backups.sh         off-site copy, run on the workstation
remote/workstation/viewmpp-pull.*          daily schedule for it
.env.example                template for the .env that lives on the host
```

Production is the base file plus the prod override. There is no parallel
definition to keep in sync.

Why the dev override exists
---------------------------

Compose **appends** `ports` when it merges an override; it cannot remove them.
Putting loopback ports in the base file would mean production published them
too. So the base file carries none, and `docker-compose.dev.yaml` adds them back
for local work.

The practical consequence: **plain `docker compose up` gives you a stack you
cannot reach.** Local commands need both files.

Prerequisites
-------------

- An Ubuntu 24.04 VPS, **4 GB RAM minimum**. The parser is capped at 1536 MB and
  its image builds Gradle during `docker compose build`.
- A domain with an **A record already pointing at the VPS**. Caddy requests a
  certificate as soon as it starts; if DNS has not propagated, ACME fails.
- Ports 80 and 443 reachable. Nothing else needs to be.

First deploy
------------

Everything happens on the server. Nothing is copied up from your machine.

**1. Get on the box and clone both repositories.** The provisioning script lives in
this repository, so the clone comes first. GitHub needs a key it will accept, either
a deploy key or your own forwarded over SSH.

```bash
ssh root@<host-ip>
mkdir /viewmpp && cd /viewmpp
git clone git@github.com:<owner>/server.git
git clone git@github.com:<owner>/parser.git
```

The parser build context is `../parser`, so the two clones have to sit next to each
other under the same parent. Any other layout breaks the build with a confusing
error about a missing context.

**2. Provision.** The script asks for a password for the account it creates:

```bash
bash server/remote/setup/init.sh
```

It makes the `dzenthai` account, puts it in the `sudo` and `docker` groups,
installs Docker from get.docker.com, and hands `/viewmpp` over to that account. It
installs nothing else and clones nothing.

**3. Write the environment file.** Compose reads it for interpolation and hands it
to the server container, so without it step 4 stops before it starts anything:

```bash
cd /viewmpp/server
cp .env.example .env
nano .env
```

Fill in `POSTGRES_*`, `RESEND_API_KEY` and `SECRET_KEY`. The server refuses to start
in prod without `SECRET_KEY`, and it wants at least 32 characters out of a random
generator. URL-encode the database password if it contains `@ : / ? # &`, because
compose drops it into the DSN as a plain string.

**4. Bring it up.**

```bash
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml up -d --build
```

**5. Verify.**

```bash
curl -fsS https://viewmpp.com/api/v1/healthcheck
# {"status":"OK","database":"OK","parser":"OK","env":"prod","version":"<sha>"}
```

Three separate facts, and the distinction is the point.

`status` is the process itself. It says `OK` whenever the endpoint answers at
all, and the HTTP code is always 200. That is what the container probe in the
`Dockerfile` reads, and it is deliberate: Caddy waits on the server being
healthy, so a sick dependency must not take the whole site down with it.

`database` and `parser` are the two things behind it, each probed with a two
second budget. Either one can be `DOWN` while the site keeps working in part -
without the database an anonymous visitor still uploads and reads a plan, and
without the parser every page that needs no parsing still serves. Alerting
belongs on these two fields, not on the HTTP code.

`parser: DOWN` is also the quickest proof that `PARSER_URL` is composed
correctly, because a wrong base sends the probe to a path that does not exist.

The verdict is cached for five seconds. The endpoint is public and unthrottled,
and without that cache every request would cost one database ping and one
outbound call to the sidecar. Nothing polls it faster than that anyway: the
container probe runs every 30 seconds.

Updating
--------

Both repositories are pulled and the stack is rebuilt in place:

```bash
cd /viewmpp/server && git pull
cd ../parser && git pull
cd ../server
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml up -d --build
```

`--build` is not optional. The server image is built locally and tagged
`server:local`, so a plain `up -d` reuses the existing layers and quietly keeps
running the old binary.

Every build leaves its layers in the build cache, and nothing else clears it. By
December 2026 it held 20 GB of the 38 GB disk, and the nightly backup refuses to
run below 1 GB free. Clear what is older than a week after each deploy:

```bash
docker builder prune -f --filter until=168h
```

**When the contract gains a field, the server goes first.** The server decodes
contracts with unknown fields refused, so a parser that already sends a new field
to an old server breaks every upload until the server catches up. Release the
server with the parser left as it is, then the parser:

```bash
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml up -d --build --no-deps server
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml up -d --build parser
```

That order applies to `project.status_date`, added with the lookahead.

Migrations run on the way up, and the server waits for them. Deploys are not
zero-downtime: `stop_grace_period: 40s` gives the old container room to finish
any verification email already in flight before Docker escalates to SIGKILL.

Since the diagnostics server was added, the surest proof that the new binary is
live is asking it - see below.

Caddy has no build stage, so a `Caddyfile` change on its own only needs the
container restarted:

```bash
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml restart caddy
```

`up -d caddy` is not enough here. Compose sees no change in the service
definition and leaves the container running, and the running container keeps
reading the old file: `git pull` replaces the `Caddyfile` with a new one, while a
single-file bind mount stays attached to the file that was there at start.
`caddy-data` survives the restart, so the certificates are not issued again.

Diagnostics
-----------

The server publishes `expvar` on a second listener, separate from the site:

```bash
docker compose exec server wget -q -O - http://127.0.0.1:6060/debug/vars
```

The scheme is not decoration. The image is Alpine, so `wget` is the BusyBox
build, and without `http://` it does not treat the argument as a URL at all -
the failures look unrelated to the real problem, `Permission denied` on a
nonexistent file or a refused connection.

It listens on `127.0.0.1` inside the container, which is deliberate and has one
consequence worth knowing: the port cannot be published to the host at all,
because Docker forwards a published port to the container's external interface
rather than to its loopback. `docker compose exec` is the only way in, and
`Validate` refuses to start production on any address that is not loopback.

Nothing guards the endpoint itself, so anything published there is readable by
anyone who can reach it. `/debug/vars` serves `cmdline` and `memstats`, neither
of them sensitive - secrets arrive through the environment, not as flags.
`/events` serves the daily usage counts of the last 30 days. They are business
data, which is exactly why the listener must stay on loopback. What each count
means is in [measurement.md](measurement.md):

```bash
docker compose exec server wget -q -O - http://127.0.0.1:6060/events
```

Local development
-----------------

```bash
docker compose -f docker-compose.yaml -f docker-compose.dev.yaml up -d
```

That publishes Postgres on `127.0.0.1:5432`, the parser on `127.0.0.1:8080` and
the server on `127.0.0.1:4000`.

To iterate on Go without rebuilding an image, start only the backing services
and run the binary on the host - `PARSER_URL` already defaults to
`http://localhost:8080`:

```bash
docker compose -f docker-compose.yaml -f docker-compose.dev.yaml up -d server-db migrate parser
go run ./cmd/web
```

Set `COMPOSE_FILE=docker-compose.yaml:docker-compose.dev.yaml` in `.envrc` and
plain `docker compose up` picks both files up.

Environment
-----------

`.env` on the host feeds two things: compose interpolation, and the `server`
container via `env_file`.

The `parser` container has no `env_file` and receives only `ENV`. It never sees
the database credentials or the Resend key - it is the one process that opens
untrusted binary input, so it is the one that gets nothing worth stealing.

| Variable | Value in production | Notes |
|---|---|---|
| `ENV` | `prod` | Turns on the `Secure` cookie flag and the `BASE_URL` guard |
| `BASE_URL` | `https://viewmpp.com` | **Must be https and not localhost.** The process refuses to start otherwise |
| `PROXIES` | `1` | One hop: Caddy. See the trap below |
| `DOMAIN` | `viewmpp.com` | Read by the Caddyfile as `{$DOMAIN}` |
| `ACME_EMAIL` | your address | Let's Encrypt account and expiry notices |
| `POSTGRES_USER` / `_PASSWORD` / `_DB` | | Compose assembles `DB_DSN` from these |
| `RESEND_API_KEY` | | No key means no verification or reset email |
| `RESEND_SENDER` | `noreply@viewmpp.com` | The domain must be verified in Resend first |
| `SECRET_KEY` | 32+ random characters | Signs every csrf token. The process refuses to start in prod without it |
| `EARLY_ACCESS_SEATS` | `100` | `0` closes early access |
| `PADDLE_ENV` | `sandbox` until launch, then `live` | Anything else stops the process at start. Billing is on only with this and all five values below set; a partial set stops the process at start |
| `PADDLE_API_KEY` | | `pdl_sdbx_apikey_...` in the sandbox, `pdl_live_apikey_...` live. Never pasted anywhere but `.env` |
| `PADDLE_CLIENT_TOKEN` | | `test_...` in the sandbox, `live_...` live. Public: it ends up in the pay page |
| `PADDLE_WEBHOOK_SECRET` | | The secret key of the notification destination pointed at `https://viewmpp.com/webhooks/paddle` |
| `PADDLE_PRICE_MONTHLY` / `_YEARLY` | `pri_...` | Events for any other price are acknowledged and ignored |
| `PADDLE_PRICE_PASS` | `pri_...` of a one-time price | The 7-day pass. Unset hides it everywhere and ignores its payments; the subscriptions keep working |
| `PADDLE_TEST_USERS` | your test account ids, comma separated | Only these accounts see the payment buttons in the sandbox; everyone else keeps early access. Ignored once live |
| `INTERNAL_USER_IDS` | your own account ids, comma separated | Visits from these accounts, and from any browser where one of them has signed in, are left out of the visitor counts. See measurement.md |
| `DIAGNOSTIC_SERVER_ADDRESS` | unset | Defaults to `127.0.0.1:6060`. Must stay on loopback in prod, and off 4000, 5432 and 8080 |
| `LOG_LEVEL` | unset | Defaults to `info`. `debug` adds a line per request |

`PORT`, `DB_DSN` and `PARSER_URL` are set in `docker-compose.yaml` and override
anything in `.env` - they point at compose service names and must not be edited
per-host.

After changing `.env`:

```bash
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml up -d
```

Migrations
----------

Migrations run on every `up`: the `migrate` service is gated on a healthy
database, and `server` waits for it to exit 0. No migration has been run by hand.

If a migration fails halfway, `migrate` marks the schema dirty and refuses to
run again until the version is forced with `force <version>`.

The `early_access` row in `quota_campaigns` is part of quota enforcement, not
ordinary campaign data. Seat claims lock it before counting active subscribers
and granting Pro. Save and share transactions instead lock the owner row before
counting, with access changes locking the project row second. Deleting the
campaign row makes seat claims fail closed.

Payments
--------

Pro is sold through Paddle Billing; Paddle is the merchant of record. Everything
is off until all five `PADDLE_` keys and ids plus `PADDLE_ENV` are in `.env`;
with them missing, the site behaves as before payments existed.

Lemon Squeezy is winding down and stopped accepting new stores (their reply of
16 November 2026). Its integration was replaced by this one. Remove every
`LEMONSQUEEZY_` line from `.env` before deploying it, and clear what its test
purchases left behind, once:

```sql
UPDATE users u SET subscription_until = COALESCE(b.prior_until, now())
FROM billing_subscriptions b WHERE b.user_id = u.id;
DELETE FROM billing_subscriptions;
```

### Sandbox

1. In the sandbox dashboard (sandbox-vendors.paddle.com): a product with a
   monthly and a yearly price and a one-time price for the pass (quantity 1 to
   1), an API key with read and write on customers, customer portal sessions
   and subscriptions, a client-side token, and a notification destination
   pointed at `https://viewmpp.com/webhooks/paddle` with every
   `subscription.*` event and `transaction.completed`. Its secret key is
   `PADDLE_WEBHOOK_SECRET`.
2. Under Checkout settings, set the default payment link to
   `https://viewmpp.com/billing/pay`.
3. Put `PADDLE_ENV=sandbox`, the key, the token, the secret, the three price ids and
   your own account ids (`SELECT id FROM users WHERE email = ...`) in
   `PADDLE_TEST_USERS` into `.env`, then `up -d`. The log says
   `billing on sandbox=true`.
4. Only the listed accounts see the payment buttons. Pay with the test card
   `4242 4242 4242 4242` (or another from the test cards in Paddle's developer
   docs) and any future date. Buy the pass on an account without Pro, then on
   one with free Pro left: the week starts at the payment in the first case and
   after the free Pro in the second.
5. Check after each step: the account page, `billing:` and `pass_purchased`
   counts in `/events`, and `billing webhook` and `pass bought` lines in
   `docker compose logs server`.

### Going live

1. In the live dashboard, create the same product and prices, an API key, a
   client-side token and a notification destination with the same URL and
   events. Every id, key and secret differs from the sandbox. Set the default
   payment link there too, and make sure the domain is approved.
2. Remove what the sandbox purchases left behind. Sandbox subscriptions are
   already ignored once live, but the Pro they granted stays until its date:

   ```sql
   UPDATE users SET subscription_until = now()
   WHERE id IN (SELECT user_id FROM billing_subscriptions WHERE test_mode);
   DELETE FROM billing_subscriptions WHERE test_mode;
   ```

3. Put `PADDLE_ENV=live` and the live values in `.env`, then `up -d`. The log
   says `billing on sandbox=false`. From now on every visitor sees the payment
   buttons, and early access stops.

### What the code relies on

- The webhook is the only thing that changes a paid plan. It is checked by its
  `Paddle-Signature` and refused when older than five minutes. An event for
  another price or another entity is answered 200 and ignored. A failure is
  answered with an error so Paddle retries it. Events can arrive out of order;
  the one with the older `occurred_at` is dropped.
- The checkout opens on `/billing/pay` with Paddle.js. Only that page lets
  Paddle scripts and frames load; every other page keeps the strict policy.
- Every checkout carries the site it was made on (`BASE_URL`), and the webhook
  ignores a checkout made elsewhere. There is one destination and it points at
  production, so a sandbox purchase from a laptop arrives there with a local
  account id that belongs to someone else in production.
- `PADDLE_ENV` and the key prefixes must agree (`pdl_sdbx_`/`test_` in the
  sandbox, `pdl_live_`/`live_` live), or the process refuses to start.
- A scheduled cancellation keeps Pro until its date; a paused subscription
  closes Pro until it is resumed.
- Deleting an account cancels its subscription first, at the end of the period
  (a paused one at once). If Paddle cannot be reached, the account is not
  deleted and the user is asked to try again.
- A pass arrives as `transaction.completed` with no subscription id. It is
  stored once per transaction id, so a repeated delivery adds nothing. Its 7
  days start at the payment, or where the account's Pro already ends. When a
  subscription ends while a pass is still running, Pro stays until the pass
  ends. A pass paid without an account id in `custom_data` is logged as
  `pass paid without an account` and has to be granted by hand.
- There is no free trial since December 2026. Reminders still go out for free
  Pro that was granted before (trials and early access) and is about to end.
  The reminder runs hourly and claims a row before sending, so a failure
  loses that one email rather than sending it twice.

Backups
-------

The database is the only state that matters. A stored contract cannot be
regenerated - the uploaded `.mpp` is deleted immediately after parsing, so for a
signed-in user the row in Postgres is the only remaining copy.

A dump is taken every night. `remote/production/viewmpp-backup.timer` fires at
03:30 UTC with up to fifteen minutes of jitter and runs
`remote/production/backup.sh` as `dzenthai`. `Persistent=true`, so a night the
server spent switched off is caught on the next boot rather than skipped.

The script runs `pg_dump` **inside** the `server-db` container and takes the
credentials from that container's own environment, so no password lives in the
script, the process list or the logs. The dump is written in the custom format,
which is compressed and allows a single table to be restored on its own.

Three things happen in an order that matters. The file is written to `.part` and
renamed only on success, because a rename on one filesystem is atomic and a
half-written file that looks healthy is worse than no file. It is then read back
with `pg_restore --list`; a dump that cannot describe itself is deleted and the
run fails. Only after that are old copies removed - rotation last, so a script
that fails every night cannot quietly eat the archive.

Thirty copies are kept, counted rather than aged, in `/var/backups/viewmpp`
(mode 0700, owner `dzenthai`). The run refuses to start with less than a
gigabyte free: a backup must not be the thing that fills the disk and stops
Postgres accepting writes. Output goes to the journal - `journalctl -u
viewmpp-backup`.

**The workstation pulls the off-site copy every day.** It used to be a manual
habit, and in December 2026 the newest copy on the workstation was three months
old. Now `remote/workstation/pull-backups.sh` copies new dumps into
`~/dev/backups/viewmpp`, checks that the newest one is a `pg_dump` archive and
no more than two days old, then keeps the newest 30. A user timer runs it at
04:30 UTC, after the server's own run, and `Persistent=true` catches up on a day
the machine was off.

It connects with a key of its own that has no passphrase, so the timer needs
nobody at the keyboard. The server lets that key do one thing - read the backup
directory - through its line in `~dzenthai/.ssh/authorized_keys`:

```
restrict,command="/usr/bin/rrsync -ro /var/backups/viewmpp" ssh-ed25519 AAAA... viewmpp-backup-pull
```

No shell, no forwarding, no writes, no other path. A stolen key gives away the
dumps and nothing else, though the dumps are the whole database, so the
workstation disk is where they need protecting.

Setup on the workstation, once:

```bash
ssh-keygen -t ed25519 -N '' -C viewmpp-backup-pull -f ~/.ssh/id_ed25519_viewmpp_backup
cat >> ~/.ssh/config <<'EOF'

Host viewmpp-backup
    HostName viewmpp.com
    User dzenthai
    IdentityFile ~/.ssh/id_ed25519_viewmpp_backup
    IdentitiesOnly yes
EOF
mkdir -p ~/.config/systemd/user
ln -sf ~/dev/projects/viewmpp/server/remote/workstation/viewmpp-pull.service ~/.config/systemd/user/
ln -sf ~/dev/projects/viewmpp/server/remote/workstation/viewmpp-pull.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now viewmpp-pull.timer
```

then put the public key on the server behind the `restrict,command=...` prefix
above, and run `remote/workstation/pull-backups.sh` once by hand: the first
connection asks about the host key, and the timer has no terminal to ask in.
After that `systemctl --user start viewmpp-pull` runs it on demand - before
anything risky, for one - and `journalctl --user -u viewmpp-pull` shows what it
did.

The pruning is not housekeeping. The privacy page promises that a deleted
account leaves the backups within 30 days, and a plain `rsync` never removes
anything: without the pruning, every dump ever pulled stays on the workstation
and the promise is false. The pruning keeps the same 30 copies the server keeps,
counted locally rather than mirrored with `--delete`, and a copy already pulled
is never overwritten (`--ignore-existing`), so a compromised server cannot empty
or spoil the off-site copies.

Pulled rather than pushed on purpose: the server holds no credentials for
anywhere else, so a compromised server cannot reach or destroy the copies.
Hetzner's own image backups cover a dead machine but not a deleted row, and they
live in the same account, so they are not the off-site copy.

Restoring has been rehearsed end to end, including dropping the production
database: stop `server` so nothing writes, drop and recreate the database,
`pg_restore` into it, check the row counts and `schema_migrations`, then bring
the stack up. `migrate` finds the version already recorded in the dump and does
nothing. The last step is not "the data is back" but "the site opens" - the
rehearsal ended with a restored database behind a stack that was still down.

The pull doubles as the check that the nightly run happened: when the newest
dump is more than two days old the unit fails, and `systemctl --user status
viewmpp-pull` says so. Not done: the dumps are not encrypted, and a failed pull
is only noticed when someone looks. Both matter more once the database holds
somebody else's plans.

Hardening
---------

SSH accepts keys only. Password logins were on until December 2026, and the
journal showed about 22,000 failed attempts a day, nearly all against `root` and
made-up user names. Three files in `remote/production` deal with it:

- `sshd-viewmpp.conf` goes to `/etc/ssh/sshd_config.d/10-viewmpp.conf`. The
  `10-` matters: sshd keeps the first value it reads for each option, and
  Ubuntu's cloud image ships `50-cloud-init.conf` with `PasswordAuthentication
  yes`.
- `fail2ban-viewmpp.local` goes to `/etc/fail2ban/jail.d/viewmpp.local`. An
  address is banned for an hour after five failures in ten minutes, and for
  longer each time it comes back, up to a week.
- `journald-viewmpp.conf` goes to `/etc/systemd/journald.conf.d/viewmpp.conf`
  and caps the journal at 500 MB. It had grown to 2.3 GB, mostly sshd noise.

As root, after `git pull`:

```bash
cd /viewmpp/server/remote/production
install -m 644 sshd-viewmpp.conf /etc/ssh/sshd_config.d/10-viewmpp.conf
sshd -t && systemctl reload ssh
apt-get install -y fail2ban
install -m 644 fail2ban-viewmpp.local /etc/fail2ban/jail.d/viewmpp.local
fail2ban-client -t && systemctl restart fail2ban
mkdir -p /etc/systemd/journald.conf.d
install -m 644 journald-viewmpp.conf /etc/systemd/journald.conf.d/viewmpp.conf
systemctl restart systemd-journald
journalctl --vacuum-size=500M
```

Keep the session open and log in from a second terminal before closing it.
`sshd -T | grep -E '^(passwordauthentication|permitrootlogin) '` should print
`no` and `without-password`, and `fail2ban-client status sshd` lists the banned
addresses.

`ufw` stays off. Docker writes its own iptables rules for published ports and
they bypass `ufw` anyway (see the traps below); sshd, the only other thing
listening, is covered by keys and fail2ban.

Logs
----

```bash
docker compose logs -f server
docker compose logs -f parser
docker compose -f docker-compose.yaml -f docker-compose.prod.yaml logs -f caddy
```

The server logs `r.URL.Path`, never the query string - share tokens travel in
URLs and must not reach the logs. If a change ever starts logging `RequestURI`,
that is a leak, not a formatting choice.

Traps
-----

**Caddy's volumes are load-bearing.** `caddy-data` holds the issued
certificates and the ACME account key. Without it Caddy re-issues on every
restart and hits the Let's Encrypt rate limit - 5 duplicate certificates per
week - after which the site serves TLS errors until the window rolls.

**`PROXIES` must match the number of proxies.** The resolver uses a
rightmost-trusted-count strategy over `X-Forwarded-For`. At `0` behind Caddy,
every request resolves to Caddy's address and all three rate limiters collapse
into one bucket for the entire internet. Set higher than the real hop count, a
client can spoof its own address by sending its own header. One Caddy, one hop,
`PROXIES=1`.

**Never add `ports:` to server, parser or server-db in the base file.** It is
what keeps them off the public interface. Docker publishes ports by writing
iptables rules that bypass ufw, so a host firewall will not save you from a
stray entry here.

**Upload limits live in two repositories.** Go caps free uploads at 10 MB and Pro
at 50 MB (`internal/user/user.go`); the sidecar's `parser.max-body-bytes` is
52428800 - the same 50 MB. Raising the paid tier above that fails at the sidecar
with no useful message. The Caddyfile sets `max_size 64MB` deliberately *above*
both, so an oversized upload gets the application's own JSON 413 rather than a
truncated stream.

**`PARSER_URL` is a base address, not an endpoint.** Go appends `/parse` and
`/healthcheck` itself. It is set in `docker-compose.yaml`, never in `.env`, so
it travels with `git pull` and needs no edit on the host - but an old value
ending in `/parse` left in a shell or an `.env` makes every upload a 404 against
`/parse/parse`, with no useful message. The healthcheck catches it: `parser`
reads `DOWN` while the sidecar is perfectly healthy.

**`RESEND_SENDER` on an unverified domain silently fails.**
`onboarding@resend.dev` works for testing only and cannot send to arbitrary
addresses.
