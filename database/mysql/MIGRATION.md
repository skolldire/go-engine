# Migration — D59

Legacy sqlcdb.New/NewWithConnector → backend.Open/atomic.Open; NewWithDB ownership transfer → atomic.Borrow (Close no-op).
Legacy zero normalization → explicit DefaultConfig plus Validate.
BaseClient logging/retry → caller-selected observation outside native SQL.
TxWithOptions/InTx → Pool.Tx and caller queries.WithTx(tx); no callback replay.
Stats/DB use native sql.DB; ErrNotFound → sql.ErrNoRows.
Provider sqlc_clients → sql.instances (D57), providers remain L20. GORM remains L12.
No aliases, legacy edits or claimed equivalence for unexecuted integrations.
