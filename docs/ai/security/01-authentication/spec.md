# Authentication and account security

Approved on 2026-12-17.

## Context

Greddit uses password-only sign-in and bcrypt. Registration currently accepts passwords of at least eight Unicode code points and at most 72 bytes.

## Goals

Support long passwords, account recovery, session control and irreversible account deletion while preserving public discussions.

## Non-goals

Password blocklist screening and migration of legacy password hashes are outside the agreed scope.

## Requirements

Accept 15 through 128 Unicode code points, inclusive. Allow spaces and user-chosen character combinations. Apply these rules wherever a new password is set. Verify the complete password at sign-in.

After a guest registers successfully, display their recovery code once and provide a link to the sign-in page. Create the user's session on successful sign-in.

Generate a cryptographically random recovery code per account and store only its hash. Accept the current username, recovery code and a policy-compliant new password for recovery. In one transaction, consume the code, replace the password hash, revoke all sessions and store the hash of a fresh code. Display the replacement code once and direct the user to sign in. Use non-cacheable responses for code display and exclude codes from URLs and logs.

Expire each session on the server at the earlier of two deadlines: 25 hours since its last authenticated activity or seven days since sign-in. Sign-in starts both timers. Activity while the session is valid refreshes only the idle timer.

Offer signed-in users two actions. Sign out revokes the current session. Sign out on all devices revokes every session belonging to the signed-in account, including the current session. Both actions expire the current browser's session cookie.

To change a password, the signed-in user must supply the current password and a new password that satisfies the password policy. Update the hash, revoke all prior sessions for this account and create a fresh session for the requesting browser in one transaction. Issue the replacement cookie after commit.

A signed-in user can rename their account by confirming their current password and choosing an available name that satisfies the registration rules. Keep the account ID and display the new name on existing posts and comments. Reserve the retired name atomically with the rename. Both registration and renaming must honor reservations. The retired profile URL returns HTTP 404.

## Technical decisions

On the deletion confirmation page, explain that posts and comments will remain publicly readable and can be individually removed beforehand. On confirmation, permanently remove the account, revoke credentials and sessions, and reserve its username. Direct links to its final profile show an account-deleted message. Preserve posts, comments and reply relationships with an unlinked “Deleted user” label.

Require current-password confirmation. Retain communities with an unlinked creator label and remove the departing user's subscriptions and votes.

Configure session cookie transport at startup via `SESSION_COOKIE_SECURE`. Local HTTP development defaults to false. Deployments serving users over HTTPS set it to true, including when a reverse proxy terminates TLS and forwards HTTP to Greddit. Use the same cookie policy for issuance, rotation and expiration. Keep HttpOnly, SameSite=Lax, Path=/ and host-only scope in both modes. Keep account links, form actions and redirects relative to the origin. Client-supplied forwarding headers cannot override the configured policy. TLS listener and certificate provisioning are deployment decisions for the future HTTPS rollout.

Use Argon2id with 19 MiB of memory (19,456 KiB), two passes and parallelism one. Generate a fresh random salt for each password hash. Apply the same profile to registration, sign-in and demo seeding, including verification of previously seeded accounts. This profile supports the agreed Unicode length range. [OWASP Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html#argon2id)

The maintainer accepts recreating the demo database when upgrading. Omitting blocklist screening is a deliberate deviation from NIST SP 800-63B-4 §3.1.1.2 and OWASP ASVS 5.0.0 requirement 6.2.4.

## Acceptance criteria

- HTTPS-01. The local demo supports its existing HTTP sign-in flow. The HTTPS configuration marks every session cookie Secure, including expiration cookies. Account navigation stays on the browser's origin in both modes.

- DEL-01. The confirmation page explains retention. After deletion the final profile reports deletion, all prior login and recovery credentials fail, and the username stays reserved. Published discussions retain their text, reply structure and other contributors' attribution.

- PW-01. New passwords at both length boundaries are accepted. Values outside those boundaries are rejected.
- PW-02. A passphrase with spaces and lowercase Unicode letters can be registered and used for sign-in, including when its UTF-8 encoding exceeds 72 bytes.
- PW-03. A change to the final character of a registered password causes sign-in to fail.
- PW-04. Registered and seeded accounts use the agreed Argon2id profile. Two registrations with the same password produce independently salted hashes.
- PW-05. After a successful password change, the new password and replacement session grant access. The old password and all prior session tokens are rejected. A rejected change preserves the current credentials and sessions.
- AUTH-01. Successful guest registration shows a recovery code with a link to `/login`. The user remains signed out until successful sign-in.
- REC-01. One valid code authorizes exactly one completed reset, including under concurrent requests. Rejected resets preserve the credentials, code and sessions. Successful recovery requires a separate sign-in and supplies a usable replacement code.
- AUTH-02. After renaming, sign-in and the profile work under the new name. Existing posts and comments show the new author name. The old profile returns 404 and the retired name cannot be claimed.
- SESS-01. A session expires after 25 hours of inactivity or seven days of total age, whichever comes first. A request at or beyond either deadline requires a new sign-in to regain authenticated access.
- SESS-02. After sign-out on all devices, every previously active token for that account is rejected on its next authenticated request. Other accounts retain access.

## Verification strategy

- HTTPS-01. Exercise sign-in, session rotation and sign-out using HTTP and a Go TLS test server with a cookie jar. Inspect Set-Cookie on issuance and expiration, follow relative redirects, and verify that forwarding headers cannot downgrade the HTTPS cookie policy. Check the same policy with an HTTP backend request to represent TLS termination upstream.

- DEL-01. Delete a test account that has renamed itself, created a community, posted and replied. Verify both profile URLs, name reservations, community and thread visibility, author labels, vote and subscription cleanup, and rejection of former credentials and sessions. Verify that an incorrect confirmation password leaves the account accessible.

- SESS-01. Use controlled timestamps to check the session immediately before and at each deadline. Verify that activity at hour 24 extends the idle deadline to hour 49 and that activity shortly before day seven preserves the absolute deadline.

- PW-01. Exercise lengths 14, 15, 128 and 129 through the new-password validation path.
- PW-02 and PW-03. Register with a multibyte passphrase, sign in with it and check rejection after changing its final character.
- PW-04. Inspect hash parameters and salts in a disposable test database. Run the demo seed twice and verify a seeded account can sign in. Record password verification latency in the demo environment.
- PW-05. Start with two active sessions. Check rejection with an incorrect current password and with an invalid new password, verifying both sessions still work. Complete a valid change, check the replacement cookie and both prior tokens, then test sign-in with each password.
- AUTH-01. Verify the one-time code display, sign-in link, absence of a session cookie and zero session rows for the new user. Sign in and verify the issued cookie grants access.
- REC-01. Check rejection with an incorrect code and with an invalid new password. Submit two valid resets using the same code and verify exactly one succeeds. Verify rejection of the old password, code and session tokens, sign-in with the new password and recovery with the replacement code.
- AUTH-02. Check rejection with an incorrect password or unavailable name. Rename an account with a post and comment and verify both author links, profile responses and sign-in under both names. Attempt to claim the retired name through registration and renaming.
- SESS-02. Sign in to one account in two browsers and a second account in a third browser. Trigger sign-out on all devices from the first browser. Check cookie expiry there, rejection of both original tokens and continued access for the second account.
