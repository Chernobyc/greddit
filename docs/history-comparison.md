# How Greddit's history was rewritten

This report covers both branches from root to tip. The original `master-origin` contains 9 commits from `fd25a85` to `94b208e`. The rewritten `master` contains 34 commits from `9e10ea0` to `94532c9`. Both histories are linear and have different roots. The mappings are based on the contents of the patches, so one original commit can map to several rewritten commits.

The application files, tests, assets, configuration, and README are byte-for-byte identical at the two branch tips. The SQL migrations account for the entire diff. The rewritten history makes it easier to follow a single operation through its schema, queries, handler, interface, and tests. Deleting a post, for example, now has its own commit with an ownership check. Originally it appeared alongside communities, feeds, and static assets.

## The nine original commits and where their changes went

Each section lists the corresponding changes in `master`. Some rewritten commits appear under multiple entries. For example, the commit that creates the posts table also adds an index that originally appeared with the comments migration.

### 1. `fd25a85` — application setup

The first commit introduced the HTTP server, configuration, database, query generation, home page, and development commands together.

- `9e10ea0` starts Echo, serves the root route, and shuts down the server on a signal.
- `31760d7` moves the listen address into typed configuration. `e94fdf2` adds panic recovery and logs each request's route, status, and duration.
- `6c3a1dc` starts PostgreSQL through Compose, connects through a pgx pool, and checks the connection at startup.
- `9feae68` introduces a templ template and buffered HTML rendering. It also brings forward Bootstrap from `6905575`.
- `fa18904` creates the users table with Goose and uses sqlc to generate Go code from SQL. `c5fa26e` pins tool versions and adds commands for database tasks, builds, and tests.

The sequence shows exactly when the server starts to depend on PostgreSQL. Startup, templating, and schema changes can each be reviewed on their own.

### 2. `2e03c16` — username validation

In the original history, PostgreSQL initially enforced the username format. The second commit introduced validation in Go, added tests, and dropped the `CHECK` constraint in a separate migration.

- `8cc86fd` validates username characters and length in the `users` package. Unit tests cover the limits of the rule.
- `fa18904` creates the table without the format constraint, eliminating the extra migration that dropped it.

The rewritten sequence makes it clear from the start where validation happens. The unit tests can exercise the rule without a database connection.

### 3. `6c5d1e2` — registration, sign-in, and sessions

The original commit changes 23 files. It introduces authentication forms, password verification, session storage, integration tests, and documentation commands together.

- `8090313` sets up PostgreSQL integration tests and applies migrations to the test database.
- `5e1de78` adds registration with bcrypt. The test verifies that duplicate usernames are rejected and error responses omit the password.
- `bf9b494` adds the session table and SQL queries to store, look up, replace, and delete sessions. `be5b4de` connects storage to HTTP sign-in and sign-out, updates the session cookie, and tests the lifecycle through HTTP.
- `c5fa26e` adds the development commands. `2103bb7` provides package documentation through pkgsite, and `ea2ad8c` provides schema documentation through SchemaSpy.

Registration can be reviewed before sessions enter the picture, and session storage can be reviewed before HTTP sign-in. Each step shows which part of authentication its test covers.

### 4. `6905575` — communities, posts, and static assets

The original commit changes 31 files. One patch adds communities, posts, and the operations on them, updates the authentication pages, and wires up static assets.

- `9feae68` brings forward embedded Bootstrap, the shared layout, and HTML rendering so the home page can use them.
- `b3e69eb` adds a standalone community migration, creation with a unique slug, and a public directory.
- `c97a3e9` adds the posts table, post creation and reading, and the global and community feeds. A test checks that user-supplied text is escaped.
- `0c06308` adds editing. The ownership check when opening the form and the author condition in the SQL update are visible in one patch.
- `902be3f` adds deletion confirmation, permission checks, and a redirect back to the community feed. `857011b` adds pagination and page number validation separately.

Each post operation has a clear scope for review. For deletion, one commit shows the confirmation form, the author's permissions, and the SQL.

### 5. `30cd215` — subscriptions, personalized feeds, and votes

The original commit adds all three features and HTMX in one step.

- `4c02b36` loads embedded HTMX in the shared layout and redirects HTMX requests to sign-in when the session has expired.
- `4f203ec` adds the subscriptions table and handlers for subscribing and unsubscribing. It supports HTMX and standard forms and tests repeated requests.
- `23abb72` shows posts from subscribed communities at `/subscriptions`. A test checks that two accounts see their own feeds.
- `b02bde1` adds the votes table, changes and removal of votes, score calculation, and sorting by score.

The sequence shows subscriptions working before the personalized feed appears. Voting gets its own patch with the schema, interface, and tests.

### 6. `38acf0c` — discussions, votes, and profiles

The original commit introduces comments, replies, comment management, voting, and profiles together. The author feed index was part of the comments migration.

- `6bd1d6e` adds the comments table, displays discussion threads, and allows replies to top-level comments on the same post. It also adds comment counts to feeds.
- `14d4090` lets authors edit and delete their comments. Tests cover permissions and verify that replies survive deletion of their parent comment.
- `1631a72` adds a separate table for votes on comments and replies. A test checks that deleting the post clears its comment votes.
- `16644bc` adds a public profile and a feed filtered by author. The `posts_author_feed_idx` index moves to `c97a3e9`, which creates the `posts` table.

Threading rules, author permissions, and voting can be reviewed independently. The posts migration shows which indexes belong to that table, and discussions can be deployed before voting is added.

### 7. `0c0b0df` — demo data and development tools

The original commit adds the database seeder, Air, containerized startup, and the switch from `go doc` to pkgsite.

- `ed5ea7e` creates the initial demo data in one transaction. The command checks the target database, and a transaction lock serializes concurrent runs.
- `0023b53` adds automatic restarts through Air with templ and sqlc generation. Air excludes generated files from its watch list.
- `2103bb7` pins the pkgsite version and provides the `task docs` command.
- `56bdfed` wires together the build, migrations, seeding, and server through Docker Compose. It incorporates the final container settings from `94b208e`.

The demo setup follows its dependencies. The seeder is introduced first, then Compose invokes it as part of deployment. Air configuration and package documentation can be reviewed independently.

### 8. `885dd34` — interface updates

In the original branch, navigation, templates, cards, discussion styles, and the community cover all change in one patch.

- Markup moves into the commits that introduce each feature. For example, the registration forms appear in `5e1de78`, post cards in `c97a3e9`, and discussion threads in `6bd1d6e`.
- `beee2c7` collects the shared styles for responsive navigation, cards, and discussions in `greddit.css`.
- `3159043` adds the WebP cover together with the code that embeds it, the markup, and the responsive styles.

Forms can be reviewed alongside their handlers when each feature is introduced. One CSS patch contains the shared visual changes, and one commit contains all the files needed for the cover.

### 9. `94b208e` — demo expansion, English interface, and ports

The final original commit expands the demo data, translates interface and error messages into English, and changes the environment settings and ports for HTTP and PostgreSQL.

- Some updates to the base demo dataset appear in `ed5ea7e`. `cab9290` adds dated posts and comments across six communities to demonstrate a second page of results. It can also extend an already seeded database.
- English copy appears in the commits for the corresponding forms and handlers. For example, `5e1de78` introduces registration error messages alongside the validation that returns them.
- `31760d7` incorporates the final HTTP listen address, `6c3a1dc` includes the local database settings, and `56bdfed` covers the ports and environment variables for containerized startup.
- `94532c9` brings together the final instructions for the demo, routes, environment, tests, and documentation. It consolidates README changes from eight original commits.

The expanded demo can be reviewed independently of the startup settings. Error messages appear alongside the code paths that return them. `master-origin` preserves the history of the switch from Russian to English.

## Differences between the final snapshots

The two branch tips match outside `migrations/`. Within that directory, eight migrations replace the original six. The table shows how the operations map to their new version numbers and how the intermediate database states differ.

| In `master-origin` | In `master` | Change |
|---|---|---|
| 01 users, 02 drop `CHECK` | 01 users | The table is created without the username format constraint. The final state is the same. |
| 03 sessions | 02 sessions | The file contents are identical. Only the version number changes. |
| 04 communities and posts | 03 communities, 04 posts | The tables are created and rolled back separately. The `posts_author_feed_idx` index moves from original migration 06 to the creation of `posts`. PostgreSQL drops the index when it drops the table. |
| 05 subscriptions and `post_votes` | 05 subscriptions, 06 `post_votes` | Subscriptions and votes now have separate steps for applying and rolling back changes. |
| 06 comments and `comment_votes` | 07 comments, 08 `comment_votes` | Discussions can be deployed before voting, and the posts index now belongs to the posts migration. |

A previous check applied, rolled back, and reapplied both migration sets on PostgreSQL 17.9. The normalized schema dumps matched. This equivalence applies when each migration sequence is run from scratch. In an already migrated database, the same version numbers refer to different operations. For example, original version 06 creates comments, while rewritten version 06 creates post votes and leaves comments for version 07. [Verification record on `master-rewrite`](tree-comparison.md)

## Reproducing the comparison

These commands use the verified commit IDs and read Git objects without switching branches.

```bash
git log --reverse --oneline 94b208e
git log --reverse --oneline 94532c9
git diff --exit-code 94b208e 94532c9 -- . ':(exclude)migrations/**'
git diff --find-renames 94b208e 94532c9 -- migrations/
```
