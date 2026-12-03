# Read · TCP, RPC, and network protocols

> **Predict before the reading.** If the client sends two complete frames back to back, what relationship do you predict between the number of frames and the number of TCP reads?

## Watch

Watch the RPC portion of MIT’s lecture. Follow one request from a client stub to a handler and back. Stop at the retry discussion and list what the caller knows after a timeout. [MIT 6.824, Spring 2020 · Lecture 2, RPC and Threads](https://www.youtube.com/watch?v=gA4YXUJX7t8)

## Read

- Choose one book assignment. In Arpaci-Dusseau & Arpaci-Dusseau, *Operating Systems: Three Easy Pieces*, online version 1.10, read chapter 48, chapter-PDF pp. 5–8 on acknowledgments and pp. 9–13 on RPC. Trace the dropped-request and dropped-reply diagrams. [Distributed Systems chapter](https://pages.cs.wisc.edu/~remzi/OSTEP/dist-intro.pdf#page=5)
- Alternatively, in Kurose & Ross, *Computer Networking: A Top-Down Approach*, 8th **Global Edition**, read printed pp. 257–267, §§3.5.1–3.5.3. Diagram the byte stream across TCP segments and distinguish a transport retransmission timeout from an application request timeout. [Publisher’s edition contents](https://www.pearson.de/media/muster/toc/toc_9781292405513.pdf)

## Apply it to AtlasDB

Draw two RPC frames delivered first as one read and then in several fragments. Mark the point at which the receiver can validate the advertised length. Trace one timeout before server execution and another after a durable mutation. State what the client would need to retry safely.

[Week 25 checklist](README.md) · [Reading library](../docs/reading.md)
