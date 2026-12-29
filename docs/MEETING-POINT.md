# Putting the meeting point online

Players find each other's matches by a join code. The codes come from a small server, the meeting point (`cmd/meetpoint`).
It also introduces the two games to each other, and passes their encrypted bytes on when their networks don't allow a
direct connection. Without it a match can still be joined by address, in one network or with an open port.

It is one Go program without other parts: no database, no files, nothing to back up. It needs a host that runs a program all the
time, takes WebSockets and has https in front.

## On your own computer, to try it

```sh
go run ./cmd/meetpoint
```

Then set the game's meeting point to `http://127.0.0.1:8080`.

## Online, on Render's free plan

As of December 2026. Any host that builds Go does as well; Fly.io's smallest machine costs about $2 a month and never sleeps.

1. Open an account at render.com with your GitHub account.
2. **New > Web Service**, and choose this repository.
3. Fill in:

   | Setting | Value |
   | --- | --- |
   | Name | your choice; it becomes the address, like `orbitfall-meet` |
   | Language | Go |
   | Branch | `main` |
   | Region | the one closest to most players |
   | Build Command | `go build -o meetpoint ./cmd/meetpoint` |
   | Start Command | `./meetpoint` |
   | Instance Type | Free |
   | Environment Variables | `IP_HEADER` = `CF-Connecting-IP` |

4. Turn **Auto-Deploy** off. Otherwise every merge into main starts the server again, and matches that it passes on break.
5. **Deploy**. When it is done, its address (`https://<name>.onrender.com`) shows "Orbitfall meeting point. Open matches: 0".
6. Put that address into `DefaultPoint` in `internal/connect/connect.go`, so that everybody's game knows it.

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
