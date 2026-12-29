# Putting a meeting point online

The game doesn't need this: join codes work by public relays, without a server or an account (docs/ARCHITECTURE.md, "Finding each
other"). What the relays don't do is pass a match on when the players' networks don't allow a direct connection, as at many schools
and offices. A server of your own, the meeting point (`cmd/meetpoint`), does. It then gives out the codes, too.

It is one Go program without other parts: no database, no files, nothing to back up. It needs a host that runs a program all the
time, takes WebSockets and has https in front.

## On your own computer, to try it

```sh
go run ./cmd/meetpoint
```

Then start the game with `-meeting-point http://127.0.0.1:8080`, or write that address into its settings (`online.meeting_point`).

## Online, on Render's free plan

As of December 2026. It takes an account at Render, which can be opened with a GitHub account, and no card. [render.yaml](../render.yaml) has all the settings.

1. Open [Render's page for this repository](https://render.com/deploy?repo=https://github.com/IhsanKhawaja/PA-Recreation) and sign in with GitHub.
2. Render shows what it will make: one web service, `orbitfall-meet`, on the free plan. Approve it.
3. After a few minutes its page shows the address, like `https://orbitfall-meet.onrender.com`. Opened in a browser it says "Orbitfall meeting point. Open matches: 0".
4. Put that address into `DefaultPoint` in `internal/connect/connect.go`, so that everybody's game knows it, and build the game again.

If Render asks for a payment method, stop: the free plan doesn't need one. The other way is **New > Web Service > Public Git Repository** with this repository's
address, and the settings from render.yaml typed in: language, build and start command, the free instance type, and the environment variable.

It doesn't start again when something is merged, because that would break the matches it passes on. A new version goes online with **Manual Deploy**.

Any other host that builds Go does as well. Fly.io's smallest machine costs about $2 a month and never sleeps.

`IP_HEADER` names the header in which the hosting service says where a visitor comes from; the limits against abuse need it. On a host without
such a header leave it out. Never name one that visitors could write themselves.

What the free plan means:

- It sleeps after 15 minutes without anybody. The first player then waits about a minute for a code; the game says so.
- 750 hours a month, which is enough for one server that is always awake.
- 5 GB of traffic a month. Direct matches need next to none. Passed-on ones take a few MB an hour for each guest, so that is over a thousand hours.
- Render may start it again at any time. Direct matches don't notice. Passed-on ones break, and there is no way back into a match yet.

## What it knows

The players' internet addresses while they are connected, and that they are in a match together. Its log says how many matches are open and how
much was passed on, without addresses. It can't read the matches it passes on.
