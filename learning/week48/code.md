# Code · Security and operational limits

> **Trace before building.** At what point should the service declare itself ready relative to validating its configuration?

## Starter files

- [Administration and lifecycle](../../code/internal/cluster/admin/admin.go) — Implement `Authorizer`, `Limits.Validate`, and the `Service` handlers for authorization, health, and graceful shutdown. Wire them into [atlasd](../../code/cmd/atlasd/main.go).
- [Frame bounds](../../code/internal/network/rpc.go) — Apply the configured size limit before accepting the frame payload.
- [Operational failure tests](../../code/testkit/cluster_test.go) — Complete `TestOperationalFailures` using a bounded disk-full fixture. Document the TLS boundary in the [operational limits outline](../docs/architecture/week48-operational-limits.md).

## Build assignment

1. Add basic authentication for administrative operations, config validation, resource limits, graceful shutdown, and health endpoints. Define expected responses for rejected operations and unhealthy states.
2. Document the intended TLS deployment path, including where connections are protected. Keep the scope at the curriculum’s basic operational controls.

## Expected result

Basic admin authentication, config validation, resource limits, graceful shutdown and health endpoints, plus a documented TLS deployment path. Exercise it with the cases in the [evaluation guide](evaluate.md).
