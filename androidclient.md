# Pomodoro Timer Client on Android (Termux)

How the Android client talks to the timer server on the PC, and how to run it in Termux.

## How it works

**Dial and connect are the same step.** `Dial` opens the TCP connection to `address:port`. When it returns without an error, you are connected. After that you send and receive frames over that connection.

```
phone (Termux)                          PC
     │                                   │  server running, listening on :3000
     │── Dial("192.168.x.x:3000") ──────▶│  TCP handshake = connected
     │── Time request frame ────────────▶│
     │◀──────────── AckTime frame ───────│  payload = remaining time
     │   show it / notify / vibrate      │
     │   ...wait a few seconds...        │
     │── Time request frame ────────────▶│  and so on
```

## What the client program does

1. **Connects.** `client.Dial(ctx, "192.168.x.x:3000", timeout)`, using the PC's address.
2. **Polls.** Send a `Time` frame every few seconds and read the `AckTime` reply. `Send` already does one request and one reply.
3. **Counts down locally.** Between polls, subtract the elapsed time yourself instead of asking every second. This saves battery and network.
4. **Alerts.** When the time reaches 0, call `termux-notification` or `termux-vibrate` (from the Termux:API add-on) using `os/exec`.
5. **Recovers from errors.** If `Send` fails, close the connection, wait a moment, and dial again.

Step 5 matters because the server closes a connection after `readTimeout` of silence (for example 30 seconds). If the client sends nothing for longer than that, the server hangs up and the next `Send` fails. Poll more often than the server's timeout, and always reconnect on error.

## Setting up Termux

1. **Install Termux** from F-Droid or its GitHub releases (the Play Store version is outdated). For notifications, also install the **Termux:API** app and run `pkg install termux-api`.
2. **Get Go on the phone:** `pkg install golang`, then clone the repo and run `go build`. Alternatively, cross-compile on the PC with `GOOS=linux GOARCH=arm64 go build` and copy the binary over, which avoids installing the whole toolchain on the phone.
3. **Find the PC's local IP** (for example with `ip addr` on Arch) and make sure the server listens on it. `":3000"` listens on all interfaces. `"127.0.0.1:3000"` only accepts connections from the PC itself.
4. **Test the connection first** from Termux with `nc 192.168.x.x 3000`. If that connects, the Go client will too.
5. **Keep it alive.** Run `termux-wake-lock` so Android doesn't suspend the process, and exclude Termux from battery optimisation in Android settings.

## Common problems

- **`localhost` on the phone means the phone itself,** not the PC. Always use the PC's LAN IP in the client.
- **The PC's firewall** may block port 3000 from other devices. If `nc` times out from the phone but works on the PC, this is usually the cause.
- **The PC's IP can change** when the router reassigns addresses. Reserve a fixed address for the PC on the router so the client config doesn't break.
- **Both devices must be on the same Wi-Fi network.** Some guest networks isolate devices from each other.

## Later improvement

Polling works with the server as it is today. If you want the phone to react instantly instead of waiting for the next poll, add server-push messages in version 2 of the protocol.
