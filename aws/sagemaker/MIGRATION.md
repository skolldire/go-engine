# Migration

| Previous identifier | Replacement |
| --- | --- |
| Application-managed SageMaker Runtime calls (no legacy go-engine adapter) | Select the endpoint name with `sagemaker.New` and call `InvokeJSON[Input, Output]`. |
