-- name: LockDemoSeed :exec
SELECT pg_advisory_xact_lock(hashtext('greddit:demo-seed'));
