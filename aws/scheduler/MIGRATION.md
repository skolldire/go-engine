# Migration

Scheduler is a new adapter. Keep the existing SQS queue and execution role
in deployment infrastructure. Bind them to the scheduler client at startup
and replace direct one-time CreateSchedule and DeleteSchedule calls with
Schedule and Cancel. Receive the original JSON body from the target queue.
