# Explain · Security and operational limits

> **Defend from memory.** After graceful shutdown, which client-visible evidence matters more for durability than a green health check on restart?

Use your own traces or measurements to complete [Operational limits and TLS deployment](../docs/architecture/week48-operational-limits.md) and support the claims you make.

- Record the admin access boundary, accepted configuration, resource limits, shutdown behavior, and intended TLS deployment path.
- Describe observed failure behavior and identify operational assumptions that still limit deployment.

## Defend without notes

1. Which failure responses can clients act on, and which require operator intervention?
2. Which security or deployment assumptions limit what this educational release can promise?
