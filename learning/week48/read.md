# Read · Security and operational limits

> **Predict before the reading.** Which operational guarantee can basic admin authentication establish in the local deployment?

## Watch

Watch Stephen Frost’s **Advanced Authentication and Encrypted Connections** (PGConf.EU 2023). Focus on how a connection is matched to an authentication rule and which party’s identity a certificate can establish. Relate those questions to AtlasDB’s administrative endpoint. [Individual talk](https://www.youtube.com/watch?v=dWO_uA1-Oxo)

## Read

- In the PostgreSQL 17 manual, read §20.1 through the description of record matching and §18.9.1 and §18.9.3 on server certificates and verifying clients. Sketch who authenticates whom. These are HTML sections with stable identifiers. [Access rules](https://www.postgresql.org/docs/17/auth-pg-hba-conf.html) · [TLS configuration](https://www.postgresql.org/docs/17/ssl-tcp.html)
- Read PostgreSQL 17 §18.5 on server shutdown. Trace an in-flight request during orderly termination and identify when the server stops accepting new work. [Shutting Down the Server](https://www.postgresql.org/docs/17/server-shutdown.html)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), ch. 1, **printed pp. 18–20**, “Maintainability” and “Operability”. Choose one operational signal that would help distinguish healthy service from a node that is up but cannot accept durable writes. [Publisher’s chapter](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch01.html)

## Apply it to AtlasDB

Write the expected observation for each of the week’s checks: unauthorized administration, an oversized frame, a disk-full write, graceful shutdown, and restart. Include what the client sees and what durable state you will inspect.

[Week 48 checklist and deliverables](README.md) · [Reading library](../docs/reading.md)
