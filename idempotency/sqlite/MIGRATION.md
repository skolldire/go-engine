# Migration

The SQLite dialect is new. Apply its schema and construct the store with
the same transaction that writes the business data. Commit the response
and business changes together.
