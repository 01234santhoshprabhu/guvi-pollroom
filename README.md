# Pollroom

A shareable live poll with anonymous browser voting and authenticated creation.

## Run locally

From this folder, run `docker compose up --build` and open http://localhost:8080. Docker Compose starts MongoDB, Redis and the web app. Create an account, enter a question with two to six distinct options, then copy the poll URL. A separate browser profile represents a second voter.

## Deploy

Build the root Dockerfile on a Go-compatible container host with HTTPS. Set MONGO_URI and REDIS_URL to private database connection strings, using rediss:// for a TLS Redis service. PORT defaults to 8080. Secure cookies are enabled by default. Disable proxy buffering for /api/polls/*/events and allow long-lived HTTP responses. Use persistent MongoDB storage. The local Compose configuration binds only to loopback.

## Design

React renders poll creation, voting and results. Gin validates input and serves the bundled frontend on the same origin. MongoDB stores users, polls and votes. A unique vote document ID combines the poll ID and a digest of a random browser cookie, so concurrent submissions from the same browser cannot add a second vote. Clearing cookies or switching browsers permits another ballot. This is suitable for informal audience polls.

Passwords are bcrypt-hashed. Redis stores expiring sessions and publishes a notification after each committed vote. Each results stream subscribes before reading its first snapshot. On notification it reads authoritative counts from MongoDB and sends them over Server-Sent Events. A 15-second snapshot recovers from a lost notification. A disconnected browser automatically reconnects. This approach favors simple recovery over throughput on very large polls.

## Acceptance checks

1. A signed-out POST to /api/polls with a JSON body must return 401. Register, then create a three-option poll.
2. Open the shared URL in two browser profiles. Vote in one and watch both totals change without refreshing.
3. Refresh the voting browser. Its chosen option should persist. Repeating a vote with the same cookie should return 409 and leave the total unchanged.
4. Submit an out-of-range choice or repeat an option label. Expect a 400 response. Open a nonexistent poll and check its error message.
5. Disconnect and reconnect one viewer while another votes. The reconnecting viewer should receive the current result.

## Walkthrough outline (3–5 minutes)

Demonstrate creating a poll, copying the URL, casting a vote in a second browser profile and seeing both results update. Explain where a vote is persisted and how Redis triggers the browser update. Describe a difficulty you personally encountered during your run, what you observed, and how you resolved it. Disclose that OpenAI Codex generated the initial implementation, and distinguish your own changes and tests. Finish with the live URL and public repository.
