# Migración de task_executor a concurrency

D56.1/D57: descarte aprobado del paquete heredado, sin wrapper ni aliases. No se elimina código en este lote. Las prioridades no se trasladan. Los timeouts cancelan cooperativamente y no hacen terminar una tarea que ignora su contexto; esperar resultados es responsabilidad del caller. Los workers contienen panic/Goexit con PanicError y liberan sus recursos; no hay logger ni métricas internos.

| Identificador heredado completo | Sustituto | Ruptura |
|---|---|---|
| `pkg/utilities/task_executor.BatchWorkPool` | Batch en el caller + concurrency.Map | No hay batching implícito ni prioridades. |
| `pkg/utilities/task_executor.ErrPoolCancelled` | context.Cause | Cancelación explícita del caller. |
| `pkg/utilities/task_executor.ErrTaskPanic` | concurrency.ErrPanic | PanicError conserva Value/Stack/Goexit sin imprimirlos. |
| `pkg/utilities/task_executor.ErrTaskTimeout` | context.DeadlineExceeded / context.Cause | Timeout cooperativo; no retorna dejando un worker oculto ejecutándose. |
| `pkg/utilities/task_executor.MetricsCollector` | Sin equivalente | Instrumentación fuera de concurrency. |
| `pkg/utilities/task_executor.NewTask` | concurrency.Task[I,O] y Job[I] | Función y entrada explícitas; prioridad retirada. |
| `pkg/utilities/task_executor.Option` | Config explícita | Sin opciones mutables ni defaults completados silenciosamente. |
| `pkg/utilities/task_executor.PriorityCritical` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.PriorityHigh` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.PriorityLow` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.PriorityNormal` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.Result` | concurrency.StreamResult[O] / Future[O] | Resultado tipado, causa y PanicError locales. |
| `pkg/utilities/task_executor.Task` | concurrency.Task[I,O] | Ya no es un objeto con prioridad mutable. |
| `pkg/utilities/task_executor.Task.Execute` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.Task.Priority` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.Task.SetPriority` | Sin equivalente directo; adaptar a Task/Job/StreamResult | Método del objeto heredado retirado; usar valores y funciones tipadas, sin prioridad mutable. |
| `pkg/utilities/task_executor.Tasker` | concurrency.Task[I,O] | Entrada/salida tipadas; sin prioridad. |
| `pkg/utilities/task_executor.WithLogger` | Sin equivalente | La herramienta no depende de logging. |
| `pkg/utilities/task_executor.WithMetricsCollector` | Sin equivalente | Observación fuera de la herramienta. |
| `pkg/utilities/task_executor.WithPrioritySupport` | Sin equivalente | Prioridades retiradas; elegir orden de entrada en el caller. |
| `pkg/utilities/task_executor.WithResultCallback` | Leer resultados / Future.Await | El caller controla callbacks y sus fallos. |
| `pkg/utilities/task_executor.WithResultTimeout` | Contexto del consumidor de resultados | No abandona tareas o workers ocultos. |
| `pkg/utilities/task_executor.WithTaskTimeout` | StreamConfig.TaskTimeout / PoolConfig.TaskTimeout | Plazo cooperativo del contexto. |
| `pkg/utilities/task_executor.WorkerPool` | concurrency.Map / NewPool | Tareas genéricas; el worker no se abandona al vencer el timeout. |
