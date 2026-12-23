# The TCP echo and chat server

## What it is

TCP gives you a reliable, ordered **stream of bytes** between two programs. The key point is that it's a stream, not a stream of messages. If you send "hello" and then "world", the receiver might get `helloworld`, `hel` then `loworld`, or anything in between. Almost every bug in this project comes from forgetting that.

You'll build two things on top of it:
1. **An echo server**, which sends back whatever it receives. It teaches the socket lifecycle (`socket → bind → listen → accept → recv/send → close`).
2. **A chat server**, where several clients connect, pick names and broadcast to each other. It teaches framing (how to split the byte stream into messages), concurrency and shared state.

Use the raw socket API of your language (Python `socket`, Go `net`, C/Rust `std::net`). Don't use anything higher-level like `asyncio` streams, `http`, or a framework.

## Commands to run

```
docker compose up -d --build
docker compose exec lab bash
```


## Roadmap and checklist

**Phase 0: Setup (0:00-0:10)**
- [ ] Pick a language and make a project folder.
- [ ] Have `nc` (netcat) ready as your test client. Have Wireshark or `tcpdump -i lo` ready to watch real packets.
- [ ] Write down the socket lifecycle from memory, then check it against the docs.

**Phase 1: Single-client echo server (0:10-0:25)**
- [ ] Create, bind and listen on `127.0.0.1:9000`, then accept one connection.
- [ ] Read in a loop and write back what you got.
- [ ] Treat a read of **0 bytes as EOF** (the peer closed) and close your side.
- [ ] Set `SO_REUSEADDR` and understand why you need it (restarting the server gives "address already in use" without it).
- [ ] Verify with `nc localhost 9000`. In Wireshark, find the SYN, SYN-ACK, ACK handshake and the FIN teardown.

**Phase 2: Concurrency (0:25-0:45)**
- [ ] Handle many clients at once with a thread (or goroutine) per connection.
- [ ] Understand why the single-client version blocks every other client while it waits on one.
- [ ] Understand the listen backlog and what happens when it's full.
- [ ] Test with 5 `nc` sessions open at once.

**Phase 3: Correctness (0:45-1:05)**
- [ ] Handle **partial writes**. `send` may write fewer bytes than you asked, so loop until everything is sent (`sendall`, `write_all`).
- [ ] Handle `ECONNRESET`, `EPIPE` and `SIGPIPE` so a client dying never crashes the server.
- [ ] Always close the socket, even on errors (`finally`, `defer` or RAII).
- [ ] Set read timeouts or idle timeouts so a silent client can't hold a thread forever.
- [ ] Understand half-close (`shutdown(SHUT_WR)`) and when you'd use it.

**Phase 4: Framing (1:05-1:20)**
- [ ] Define the protocol as newline-delimited text (`\n` ends a message).
- [ ] Keep a **per-connection buffer** across reads. A single read can contain half a message or three messages, so split on `\n` and keep the remainder.
- [ ] Enforce a **max line length** (say 4 KB) and disconnect clients who exceed it. Otherwise a client can make you buffer forever.
- [ ] Test by sending `printf 'hel'; sleep 1; printf 'lo\n'` through `nc`.

**Phase 5: Chat server (1:20-1:45)**
- [ ] Keep a shared registry of connected clients, protected by a mutex or by a channel owned by one goroutine.
- [ ] Add a nickname handshake (`/nick alice`), with unique names enforced.
- [ ] Add broadcast: a message from one client goes to all the others, prefixed with the sender's name.
- [ ] Add the commands `/who`, `/quit` and `/msg <name> <text>`.
- [ ] Announce joins and leaves, and remove clients cleanly from the registry on disconnect.
- [ ] Handle the **slow-reader problem**. If one client doesn't read, a blocking `send` to it must not freeze the broadcast to everyone else. Use a per-client outgoing queue with a writer thread, and drop or disconnect clients whose queue fills.

**Phase 6: Your own client (1:45-1:55)**
- [ ] Write a small client that connects, reads from stdin and prints incoming messages **at the same time**. This needs two concurrent loops, since a blocking `input()` would stop you seeing messages.

**Phase 7: Break it (1:55-2:00, and likely a bit over)**
- [ ] Open 500+ simultaneous connections with a script.
- [ ] Kill a client with `kill -9` mid-message.
- [ ] Send binary garbage and a 10 MB line without a newline.
- [ ] Connect and never send anything.
- [ ] Press Ctrl-C on the server and make sure it shuts down cleanly (close the listener, tell the clients, wait for the handlers).

## Definition of done

You're finished when you can explain, without looking:
1. Why a read can return fewer or more bytes than one message.
2. What a read of 0 bytes means, and how that differs from an error.
3. What happens when your thread-per-connection design reaches 10,000 clients. This leads directly into project #5, the event loop.

Which language are you using? I can give you language-specific pitfalls before you start, such as Python's `sendall`, Go's goroutine-per-connection idioms, or Rust's ownership with shared client state.