# Migration

Step Functions is a new adapter. Keep state machine definitions and role
provisioning in infrastructure. Replace application calls to StartExecution
and DescribeExecution with Start and Describe, then use Result[T] to decode
the successful output from the same snapshot.
