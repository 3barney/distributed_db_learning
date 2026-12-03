# Code · TCP, RPC, and network protocols

> **Trace before building.** What should the receiver do with the bytes it already has when one frame ends halfway through a read?

Expose the single-node engine through a TCP RPC server and client with framed, size-bounded requests, request IDs, timeouts, and protocol tests.

- Define the wire frame and response, including length bounds and a request ID. Enforce the bound before allocating a claimed payload size.
- Support multiple requests on a connection and incomplete reads. Specify behavior for malformed frames and disconnects.
- Implement a client timeout and record request IDs in diagnostic traces so retries can be distinguished from independent requests.

## Starter files

- Define serialization for `Request` and `Response` and implement `FrameCodec.ReadFrame` and `WriteFrame`. Wire `Server.Serve` to `LocalHandler.Handle`, then implement `Dial` and `Client.Call`. Use context deadlines for bounded client waits. The request identity fields provide space to observe retries before the later deduplication exercise. [TCP client, server, and frame stubs](../../code/internal/network/rpc.go) · [Server command](../../code/cmd/atlasd/main.go) · [CLI command](../../code/cmd/atlasctl/main.go)
- Build `TestRPCFraming` and `TestAmbiguousRPC`, recording request boundaries and allowing a response to disappear after the underlying call. [Protocol test stubs](../../code/internal/network/rpc_test.go)
