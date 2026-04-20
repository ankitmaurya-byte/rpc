# RPC Microservice Demo — gRPC vs dRPC vs JSON-RPC vs Connect

Four tiny Go services, one shared `Greeter` contract, one unified client.
Flip between protocols to see ergonomics, wire format, and ecosystem tradeoffs side-by-side.

## What is RPC?

**Remote Procedure Call** = call a function on another process/machine as if it were local.
Abstractions you pick between:

1. **Transport**  — TCP, HTTP/1.1, HTTP/2, HTTP/3, WebSocket, QUIC, shared memory
2. **Encoding**   — JSON, Protobuf, MessagePack, FlatBuffers, Cap'n Proto, Avro
3. **Schema**    — IDL file (`.proto`) vs schemaless (JSON)
4. **Pattern**   — unary, server-stream, client-stream, bidi-stream, pub/sub

Every "RPC framework" is just a specific combo of those four.

## The four in this repo

| Framework     | Transport    | Encoding       | Schema | Streaming | Browser   | Port  |
|---------------|--------------|----------------|--------|-----------|-----------|-------|
| **gRPC**      | HTTP/2       | Protobuf       | `.proto` | full    | via proxy | 50051 |
| **dRPC**      | raw TCP      | Protobuf       | `.proto` | full    | no        | 50052 |
| **JSON-RPC**  | TCP / HTTP   | JSON           | none   | no        | yes       | 50053 |
| **Connect**   | HTTP/1.1+2   | Protobuf+JSON  | `.proto` | full    | native    | 50054 |

## When to pick what

### gRPC — default for polyglot microservices
- **Why**: 10+ languages, battle-tested, deadlines/cancellation/interceptors, streaming.
- **When**: service mesh, K8s, multi-language teams, large orgs (Google, Netflix, CNCF).
- **Better than**: REST for internal traffic — smaller payload, typed, faster.
- **Pain**: HTTP/2 requires TLS on most proxies; browser needs grpc-web shim.

### dRPC — gRPC but lean
- **Why**: storj.io built it because gRPC's code size + alloc overhead hurt their
  storage nodes. Same `.proto`, drop HTTP/2, drop reflection, drop connection mgr.
  Binary ~5x smaller, ~2-10x faster under contention.
- **When**: Go-only internal fan-out, edge nodes, CPU/memory-constrained boxes.
- **Better than gRPC**: lower overhead, simpler to reason about the wire.
- **Pain**: Go-first (Rust exists), no browser, fewer prebuilt middlewares.

### JSON-RPC 2.0 — radical simplicity
- **Why**: text format, no codegen, anyone can curl it, easy to debug with eyeballs.
- **When**: public APIs consumed by varied clients (Ethereum, Bitcoin, MetaMask,
  VS Code LSP all use it), CLI tools, scripts, intra-team toy services.
- **Better than gRPC**: zero build-step, browser-native, hand-writable.
- **Pain**: no schema = drift; slower/fatter than protobuf; no native streaming.

### Connect (connectrpc.com) — gRPC for humans + browsers
- **Why**: Buf team's answer to "gRPC great, but our frontend can't talk to it."
  One handler serves gRPC + gRPC-Web + Connect protocols on plain HTTP/1.1.
  Works with `curl` AND generated typed clients.
- **When**: you want gRPC's schema/tooling but also browser/mobile without a proxy.
- **Better than gRPC**: no h2c/grpc-web gymnastics, debuggable over HTTP/1.1+JSON.
- **Pain**: fewer target languages than gRPC; slight perf tax vs raw gRPC/dRPC.

## Other alternatives worth knowing

| Framework         | Niche                                                         |
|-------------------|---------------------------------------------------------------|
| **Twirp**         | Simpler gRPC-like on plain HTTP/1.1 (Twitch). Predecessor vibe of Connect. |
| **Cap'n Proto**   | Zero-copy encoding, promise pipelining (chain RPCs without round-trips). |
| **Thrift**        | Facebook/Apache. Similar era to protobuf; still runs huge workloads. |
| **Avro RPC**      | Schema-embedded-in-message; Kafka-adjacent ecosystems.        |
| **tRPC (TS)**     | TypeScript-only, types-from-server, no IDL. Full-stack TS monorepos. |
| **MessagePack-RPC** | Binary JSON, light, used in Fluentd / Neovim.              |
| **JSON over HTTP (REST)** | Not RPC strictly but the universal baseline.          |
| **WebSocket + custom** | For firehose fan-out where RPC framing adds latency.    |
| **NATS / AMQP req-reply** | RPC over a message bus — decoupled, routable, retryable. |
| **SOAP / XML-RPC**| Legacy enterprise; avoid unless forced.                       |

## Decision cheatsheet

```
need browser client?              -> Connect (or JSON-RPC)
need raw speed & Go-only?         -> dRPC
polyglot org, standard stack?     -> gRPC
public/debuggable/scriptable API? -> JSON-RPC
schema-less TS-only full stack?   -> tRPC
zero-copy / chained calls?        -> Cap'n Proto
async fire-and-forget at scale?   -> NATS/Kafka, not RPC
```

## Run it

Prereqs: Go 1.25+, `protoc` compiler.

```bash
# Ubuntu: sudo apt install -y protobuf-compiler
make install-tools   # go protoc plugins
make gen             # generate gen/ from proto/greeter.proto
make tidy            # resolve deps

# In 4 terminals:
make grpc
make drpc
make jsonrpc
make connect

# Then:
make client
```

Expected client output: four blocks, each printing a unary reply and
(for gRPC/dRPC/Connect) three streamed messages.

## Layout

```
proto/greeter.proto           shared schema (one .proto, four servers use it)
gen/                          generated Go (created by `make gen`)
cmd/grpc-server/              HTTP/2 + protobuf
cmd/drpc-server/              raw TCP + protobuf
cmd/jsonrpc-server/           TCP + JSON, no schema
cmd/connect-server/           HTTP/1.1+2, protobuf OR JSON
cmd/client/                   talks to all four
```

## Mental model

Pick by **who talks to you** and **how hot is the path**:

- **Browser/public** → Connect or JSON-RPC
- **Internal polyglot** → gRPC
- **Internal Go hot path** → dRPC
- **Humans with curl** → JSON-RPC
- **Queue-decoupled** → not RPC, use a broker
