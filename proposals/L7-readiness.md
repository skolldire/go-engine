# Preparación de L7

## Estado por fase

| Fase | Estado | Evidencia |
|---|---|---|
| A | Desbloqueo integrado | L4, L5, L6, L8 y L10/L10b reconciliados. Puerto validation sin dependencias externas y adaptador playground separado. Excepción resilience/retry en decisions.md. Conversor nombrado y guías comprobados. |
| B | Implementaciones calificadas por lote | Linux ARM64 con SQL, GORM, Redis, Memcached, MongoDB, Kafka, RabbitMQ, gRPC y OTLP. Calificación previa en un entorno emulado para SQS, S3, SNS, SSM, DynamoDB y SES, y mapeo de error Lambda. Cognito pasó la integración Linux con AWS Emulator 1.0.918. El fixture de protocolo cubre MFA. |
| C | Ensamblaje extremo a extremo calificado | HTTP, SQLite, Redis, SQS y middleware de telemetría mediante providers con nombre, preset full y engine.Stack. Los proveedores devuelven valores de Go que el llamador inyecta en las rutas. |
| D | Preparación local | Diez referencias heredadas conservadas en la revisión anterior al retiro y orden de publicación calculado. |

La matriz tiene 1.130 filas y todos sus identificadores legacy aparecen una vez.
El harness comprobó 712 enlaces de evidencia.

| Migrados | Con ruptura | Planificados | Huecos | Descartes aprobados |
|---:|---:|---:|---:|---:|
| 10 | 702 | 0 | 0 | 418 |

AWS Emulator 1.0.918 calificó en Linux ARM64 el alta, la confirmación
administrativa, el inicio de sesión, el rechazo de una contraseña incorrecta
y la renovación de tokens. Las pruebas de protocolo cubren la confirmación
pública, la inscripción TOTP y la respuesta al desafío.

## Verificación global

`make all` pasó en macOS ARM64 y en un contenedor Go 1.27.4 Linux ARM64.
El catálogo, los límites de dependencias, la matriz y el chequeo de API AWS
pasaron. Las últimas pruebas de protocolo y ejemplos AWS se ejecutaron
también en Linux. En la calificación previa, SQS redirigió un mensaje fallido a la DLQ
configurada y pasó la comprobación de fugas. Se verificó el orden de 87
módulos nuevos o aún sin publicar, en cinco lotes.

La entrada a L7 cumple cinco de seis criterios de la matriz. El criterio
pendiente es la publicación del tag v0.30.0 por su propietario.
Las rutas /native de L14 están aprobadas para publicación.

## Retiro aplicado

El checkout de desarrollo ya usa una raíz sin go.mod. El builder vive en
`github.com/skolldire/go-engine/engine`. Se retiraron las familias coordinadas,
el ejemplo heredado y el harness que dependía del módulo raíz. Los módulos
anidados independientes siguen en el catálogo y en go.work.

Se retiró el flujo de versionado coordinado de esta rama. El último release
heredado se puede crear a partir de la revisión
`a561bc526c80a955395d33d88fb0ed56906f2510` usando el [plan de tags](L7-release-order.md).
El inventario compara esa revisión con la matriz vigente mediante
`./scripts/check-legacy-parity.sh`.

El ejemplo temporal de órdenes carga YAML, valida los aliases y el cuerpo
HTTP, usa una transacción SQLite y ejerce Redis, SQS, health, trazas y
apagado de los listeners. La prueba usa servicios descartables en Linux.

## Mensajes de commit sugeridos

| Lote | Mensaje |
|---|---|
| A1 | `docs(modularization): reconcile implemented lots with legacy parity` |
| A2 | `feat(config): convert legacy named instances` |
| A3 | `docs(migration): qualify identifier-level wave two guides` |
| A4 | `docs(modularization): record approved closeout decisions` |
| A5 | `refactor(validation): separate the port from go-playground` |
| L8 | `feat(presets): qualify the standalone HTTP orders service` |
| L9 | `feat(telemetry): add OTLP exporters and HTTP middleware` |
| L11 | `feat(database): add atomic SQL pools and four native backends` |
| L12 | `feat(database): add GORM and standalone SQL dialects` |
| L13 | `feat(database): add idempotency, inbox and outbox SQL stores` |
| L14 | `feat(database): add standalone Redis, Memcached and MongoDB adapters` |
| L15 | `feat(messaging): add Kafka and RabbitMQ with explicit acknowledgement` |
| L16 | `feat(rpc): add independent gRPC client and server` |
| L17.1 | `feat(aws): add shared sessions and named SQS queues` |
| L17.2 | `feat(aws): add storage, pubsub, secrets and queue batches` |
| L17.3 | `feat(aws): add typed tables, email, authentication and functions` |
| L19 | `testkit: add adapter fakes and a Redis protocol fixture` |
| L20 | `feat(engine): assemble named adapters with explicit shutdown` |
| D | `docs(release): prepare the final legacy tags and root cleanup` |
| L7 | `refactor!: remove coordinated legacy modules and root Go module` |
| Ejemplo temporal | `test(example): verify the YAML-driven orders builder end to end` |
