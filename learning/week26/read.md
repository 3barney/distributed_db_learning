# Read · Clocks, ordering, and failure models

> **Predict before the reading.** If wall clocks are swapped between processes but the delivery schedule is unchanged, which ordering claims do you predict will survive?

## Watch

Watch the Lamport timestamp walkthrough. Pause before the receive event, compute its timestamp, and test whether timestamps alone reveal a causal link between two events on different processes. [Martin Kleppmann · Distributed Systems 4.1, Logical time](https://www.youtube.com/watch?v=x-D8iFU1d-o)

## Read

- Lamport, “Time, Clocks, and the Ordering of Events in a Distributed System” (1978), printed pp. 558–561. Redraw the event diagram, mark local and message edges, and restate the clock condition. Explain the significance of two events with no directed path between them. [Lamport paper](https://lamport.azurewebsites.net/pubs/time-clocks.pdf)
- Kleppmann, *Designing Data-Intensive Applications*, 1st ed. (2017), chapter 8, printed pp. 280–283 on fault detection and timeouts, and pp. 287–291 on clocks. Name a delayed-message execution and a crashed-process execution that produce the same local observation. [O’Reilly, chapter 8](https://www.oreilly.com/library/view/designing-data-intensive-applications/9781491903063/ch08.html)

## Apply it to AtlasDB

Draw a three-process history with one message exchange and one concurrent pair. Annotate it with logical timestamps and a plausible conflicting wall-clock order. For a timeout, identify the safety claim you can still preserve and the progress claim that depends on the failure assumptions.

[Week 26 checklist](README.md) · [Reading library](../docs/reading.md)
