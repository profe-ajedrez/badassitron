# Migration record index (historical)

The reports below describe earlier development checkpoints. References to
defaults, pending work, and rollback options apply to the source recorded in
each report. See the [release checklist](RELEASE_STATUS.md) for current work.

| Stage | Historical records | Live disposition |
| --- | --- | --- |
| M0–M2 | [Master plan](../reports/migration/notes/MIGRATION_MASTER_PLAN.md), [decision ledger](../reports/migration/notes/MIGRATION_DECISIONS.md), [contract](../reports/migration/notes/DEC128_MIGRATION_CONTRACT.md) | Former whole-package opt-in and rollback mechanisms were retired |
| M3 | [Validation history](../reports/migration/notes/MIGRATION_VALIDATION.md), [performance history](../reports/migration/notes/MIGRATION_PERFORMANCE.md) | Imported `uint128` adapter is default; rollback code removed |
| M7-A | [Source consolidation](../reports/migration/m7a-source-consolidation-20261117.md) | Historical implementation removed from production |
| M7-C | [Adapter tuning](../reports/migration/m7c-adapter-performance-20261118.md) | Historical checkpoint |
| M7-D | [AddCarry optimization](../reports/migration/m7d-addcarry-review-20261118.md) | Optimization retained in production |
| M7-F | [A/B harness](../reports/migration/m7f-interleaved-evaluation-20261118.md) | Experimental tooling and evidence, not a parser promotion |
| M7-G | [Parser decision](../reports/migration/notes/Informe_M7G_parser_final.md) | **Rejected** parser optimization; no production change |

Links in this index point to evidence included in the repository. Some raw
benchmark outputs are held in separate historical archives.
