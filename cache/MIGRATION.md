# Migration

Replace application-specific cache-aside lookup and fill logic with
`GetOrLoad`. Keep the existing storage backend behind `Store[V]` and
propagate storage errors separately from misses.
