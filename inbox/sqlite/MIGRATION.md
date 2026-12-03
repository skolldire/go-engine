# Migration

The SQLite dialect is new. Apply its schema, then bind the inbox store to
the same transaction as the business update. Acknowledge the message after
commit.
