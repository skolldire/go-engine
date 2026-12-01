# engine/providers/aws/queue

Open a queue using an alias from a configuration snapshot.

```yaml
aws:
  queue:
    instances:
      pedidos:
        name: orders
```

Call Open with a borrowed AWS session and supply application decorators in
queue.Dependencies. By default the provider injects a concurrency limiter with
the configured number of workers.
