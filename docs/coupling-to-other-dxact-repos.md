# Coupling to other DrawExact repositories

DrawExact spans several `dxact_*` repositories. Developers often keep them as
sibling directories under one parent folder for tooling and documentation.

Telemetry events consumed by this service are emitted from **dxact-draw**. That
repository owns the emit contract (`dxact-draw/docs/observe-event-contract.md`).
This repository documents what it ingests and expects
(`docs/consumed-event-contract.md`) and must follow changes from the owner; it
does not define a second catalogue on the wire.

Mechanical parity is the shared JSON envelope and the Phase 1 `Application opened`
parameters. The fixture corpus in `testdata/phase1-fixtures/` is the worked
example both sides test against.