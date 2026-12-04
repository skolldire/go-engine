# confmigrate — D57

Comando independiente; Go 1.27.0+ y go.yaml.in/yaml/v3 v3.0.6 ya resuelto por el repositorio. No API de librería, engine ni lectura implícita del entorno.

Desde el repositorio:

```sh
(cd tools/confmigrate && GOWORK=off GOTOOLCHAIN=local go run . ../../example/config/application.yaml)
(cd tools/confmigrate && GOWORK=off GOTOOLCHAIN=local go run . -o /tmp/application-new.yaml ../../example/config/application.yaml)
(cd tools/confmigrate && GOWORK=off GOTOOLCHAIN=local go run . -check ../../example/config/application.yaml)
```

El exit status del binario es0 sin errores,1 con errores o cambios pendientes en -check y2 por uso incorrecto. go run informa por separado el exit status del programa. -check no escribe, aunque se suministre -o. Nunca se sobreescribe la entrada (incluidos enlaces al mismo archivo); stdout es el destino predeterminado. El presupuesto de entrada es1MiB, un documento, raíz mapa y profundidad de nodos128. Estos límites internos mantienen acotado el conversor; no son límites de los adaptadores.

La tabla de secciones verificada está en ../../config/README.md. Los providers heredados usan esos ConfigKey y el engine lee router/log/health. Se renombra la sección; una lista de mapas de una entrada o un mapa de instancias se convierte a `instances: {nombre: cfg}`. Los nombres son `[a-z0-9_-]+`, sin duplicados. Kafka heredado decodifica una sola Config: precisión aprobada, se conserva bajo `kafka.instances.default` y se avisa. Una sección ya convertida es idempotente y conserva sus bytes. Las secciones únicas solo se renombran.

No inventa defaults. L11 añade únicamente el mapeo SQL revisado descrito al final; los campos de los demás adaptadores quedan para sus lotes. Unknown sections se conservan con aviso. Los avisos identifican secciones, no imprimen valores. Las formas singulares inválidas que un provider múltiple ignoraba se avisan y se rechazan; no se descartan silenciosamente. Colisiones entre nombre antiguo y nuevo son error.

Se usa yaml.Node para preservar comentarios, orden, estilo escalar y referencias de anchors en lo posible. Al mover un nodo se conserva su identidad; los aliases se verifican sin descender recursivamente en ellos. Un alias como sección que necesita reestructuración se rechaza expresamente: no se modifica silenciosamente su target compartido. Las referencias a anchors de secciones movidas se conservan y avisan. Si una referencia quedara rota, se rechaza sin escribir salida.

Pruebas golden: listas, mapas, comentarios, anchors y el example heredado; tabla de todas las secciones, colisiones/nombres inválidos, CLI e idempotencia. FuzzConversion acotado verifica ausencia de panic, YAML válido e idempotencia para conversiones aceptadas. Sin servicios, sockets ni dependencias de testing adicionales.


## L11 / D59 SQL fields

Only sqlc_clients/sql.instances receives SQL field conversion. max_open_connections, max_idle_connections, conn_max_lifetime, conn_max_idle_time and timeout become pool.max_open/max_idle/max_lifetime/max_idle_time/operation_timeout. Timeout no longer wraps raw queries. driver maps explicitly to backend postgres/mysql/sqlite; mariadb becomes backend mysql plus flavor mariadb. Unknown driver, DSN, logging/resilience toggles and collisions require manual migration and cause an error before writing; values are never printed. sql_clients/gorm remains untouched for L12. Missing new required fields/default choices are the caller's responsibility; structural conversion is not successful adapter validation.


| Campo heredado | Destino | Unidad y cambio de defaults |
|---|---|---|
| max_open_connections | pool.max_open | Entero positivo; cero/negativo heredado normalizaba a100 y ahora exige decisión manual. |
| max_idle_connections | pool.max_idle | Entero; cero heredado normalizaba a10, nuevo cero desactiva idle; conversión automática exige positivo. |
| conn_max_lifetime | pool.max_lifetime | Duración con unidad; cero heredado era5m, nuevo cero ilimitado: requiere decisión manual. |
| conn_max_idle_time | pool.max_idle_time | Duración con unidad;0s sigue sin límite, negativos requieren corrección manual. |
| timeout | pool.operation_timeout | Duración positiva; antes cubría wrappers, ahora solo Tx. Cero/negativo exige elección manual. |

No se convierten duraciones numéricas sin unidad ni escalares ambiguos. Los errores no imprimen valores. El operador debe completar Host/Database/Username y revisar Pool.MaxIdle frente a MaxOpen; la conversión no valida un Config de backend completo.

AWS settings move to aws.session. Named service lists move to the corresponding
aws.storage, aws.queue, aws.pubsub, aws.mail, aws.secrets or aws.table instances.
After conversion, review per-instance fields against each adapter's migration
guide. Set the physical resource name explicitly and move reusable credentials
to the AWS standard credential chain.

## Implementation notes

- Section mappings follow the verified D57 provider/engine convention. Field mappings are deliberately empty here; each adapter lot supplies its reviewed field map. SQL instances only get the reviewed L11 field mappings, never GORM's.
- YAML nodes are moved, not decoded and re-encoded, so anchors keep their identity. Aliases are verified by pointer without descending into them, since cycles are legal.
