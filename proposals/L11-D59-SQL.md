# L11 — D59 propuesta de contrato SQL

Estado: D59 y recomendaciones aprobadas por el usuario; versiones, ConnConfig inyectado y precisión UTC también aprobados. Fecha: 2026-11-23.
Las alternativas pendientes descritas en el texto histórico no son el contrato vigente: prevalecen las recomendaciones aprobadas y las precisiones finales. Implementación autorizada; aceptación solo según evidencias ejecutadas.
D59 es el siguiente identificador libre encontrado después de D58 en decisiones,
contratos, respuestas y RELEASING. D56/D57 no se reabren. Las recomendaciones y precisiones finales están aprobadas. La implementación y sus evidencias se registran en RELEASING.md y en los RELEASE_NOTES de cada módulo.

## Preflight e inventario comprobados

feature/split, HEAD09b9b16. L10/L10b/L10c está staged; índice preservado.
Go1.27.4 darwin/arm64, GOTOOLCHAIN=local, GOROOT=/Users/seven/sdk/go1.27.4;
src/fmt completo y go test fmt pasan. Inventario check pasa:1071 identificadores,
59 capacidades,586 filas PLANIFICADO. guides pasa239 filas. Sin publicación/CI
ni integración con motores ejecutada en esta fase.

Versiones: raíz GOWORK=off no selecciona pgx/mysql/modernc. example resuelve
pgx/v5 v5.11.0 (go list -m confirmado); ese es el candidato PostgreSQL, sin
actualizarlo. database/sqlc usa mattn/go-sqlite3 v1.14.52; database/sql usa
GORM sqlite v1.6.0, fuera de L11. modernc.org/sqlite es obligatorio por D56.9
pero no está resuelto/caché local identificado. go-sql-driver/mysql tampoco.
Sus versiones exactas necesitan selección y aprobación antes de incorporarse:
no se inventa una versión ni se sustituye modernc por mattn. Falta revisar sus
versiones elegidas antes de prometer semánticas específicas de driver.

| Origen real | Destino | Acción | Prueba requerida |
|---|---|---|---|
| sqlcdb.Config, New/build | atomic.Config + backend.Config/Open | adaptar: defaults explícitos, sin normalizar ceros | validación, Ping, fallo parcial |
| NewWithConnector | atomic.Open | conservar constructor explícito | connector stdlib controlado |
| NewWithDB adopta y cierra | atomic.Borrow | ruptura: pool prestado no se cierra/reconfigura | ownership |
| DBTX y DB | *sql.DB / atomic.DBTX | conservar superficie database/sql, sin interceptar queries | fixture sqlc real |
| Tx/TxWithOptions/InTx | Pool.Tx y bind local queries.WithTx | adaptar, sin retry ni logger | commit/rollback/panic/Goexit |
| Exec/Query/Prepare con BaseClient | DB nativo | excluir wrappers; contexts pertenecen al caller | rows vivas hasta Close |
| ErrNotFound/IsNotFound | sql.ErrNoRows / errors.Is | stdlib, sin alias nuevo | query vacía |
| Ping/Stats/Close | Pool.Check/Stats/Close | adaptar ownership | health y cierre |
| sqlc provider.ConfigKey sqlc_clients | sql.instances (D57) | forma conservada; providers siguen L20 | conversor golden |
| gormsql | L12 | excluir de implementación L11 | no modificar GORM |
| SQLite CGO heredado | database/sqlite modernc | desarrollar, D56.9 | CGO_ENABLED=0 y motores reales |

El heredado abre con sql.Open/OpenDB, configura el pool y hace PingContext.
Ceros/negativos de MaxOpen/MaxIdle/lifetime/Timeout reciben defaults positivos.
QueryContext/QueryRowContext usan contexto original para no invalidar Rows;
Exec y transacciones pasan por BaseClient/resilience. Tx puede repetir el
callback; recupera panic para rollback, pero no contiene un camino explícito de
Goexit con el mismo flag. Ping falla cerrando el pool, descartando error de Close.
El logger WrapError y trace pueden incluir la consulta. No se trasladan.
Los tests heredados de InTx usan fakeQueries, no una prueba de sqlc generado.
Los consumers encontrados son providers y sus tests; example usa el ensamblado
heredado/GORM, no demuestra paridad de una aplicación sqlc nueva.

## 1. atomic: stdlib-only, sin framework de consultas

Se propone conservar del contrato local DBTX, Open, Borrow, Pool.Tx, Stats y
Close; añadir defaults/validación y acceso DB/Check explícitos. DBTX tiene solo
ExecContext, PrepareContext, QueryContext, QueryRowContext con firmas database/sql.
No es un método de ejecución universal ni almacena transacciones en contextos.

```go
type Config struct {
    MaxOpen int                 // D100, >0
    MaxIdle int                 // D10, 0..MaxOpen
    MaxLifetime time.Duration   // D5m, >=0; cero sin límite
    MaxIdleTime time.Duration   // D0, >=0
    OperationTimeout time.Duration // D30s, >0, solo Tx
    StartupTimeout time.Duration   // PROPUESTO D5s, >0
}
func DefaultConfig() Config
func (Config) Validate() error
func Open(context.Context, Config, driver.Connector) (*Pool, error)
func Borrow(*sql.DB) (*Pool, error)
func (*Pool) DB() *sql.DB
func (*Pool) DBTX() DBTX
func (*Pool) Check(context.Context) error
func (*Pool) Tx(context.Context, *sql.TxOptions, func(context.Context,*sql.Tx) error) error
func (*Pool) Stats() sql.DBStats
func (*Pool) Close() error
```

Todos los Config llevan tags snake_case mapstructure/json, incluidos los anidados.
Validate en orden; literales sin completar defaults. ConfigError{Field,Reason}
envuelve ErrInvalidConfig. Centinelas propuestos: ErrInvalidConfig,
ErrInvalidCall, ErrNilContext y ErrCommitOutcomeUnknown (D30 local). No ErrNotFound,
ErrConnection universal, callbacks de logging ni dependencias de health/client.
ConfigError/Error no imprimen valores de configuración.

Open valida antes de crear sql.OpenDB, aplica límites, hace PingContext con el
menor plazo caller/StartupTimeout y cierra en fallo, conservando ambas causas.
Un connector nil tipado se rechaza al construir mediante reflect. Sus métodos
pueden ejecutar callbacks; no se promete que sean puros. El pool posee sus
conexiones; no posee recursos ajenos del connector fuera de database/sql.

Borrow no configura ni hace Ping; Close es no-op sobre el DB prestado. Tx de un
Borrow usa solo el contexto del caller: excepción explícita porque Borrow no
recibe Config. Alternativa pendiente: Borrow(Config,*sql.DB), cambiando la firma
local para permitir el mismo OperationTimeout. Recomendación: conservar la firma
local y documentar la diferencia, evitando una política oculta.

Close de pool propio sigue sql.DB.Close: seguro concurrente/idempotente según
stdlib, puede esperar operaciones y NO tiene cancelación forzada. No se promete
Shutdown(ctx) ni se envuelven cierres en goroutines. DB/DBTX nativos permiten
operar fuera de Tx: el módulo no limita esas consultas ni invalida referencias.

## 2. Transacciones y errores de commit (decisión crítica)

BeginTx recibe el contexto caller o su derivado OperationTimeout. Se copia
TxOptions. No se añade goroutine: database/sql puede usar las suyas. El callback
recibe ese contexto y el *sql.Tx explícito; queries.WithTx se llama en el caller.
Sin helper InTx genérico adicional hasta demostrar necesidad con un fixture.

Retorno nil: Commit exactamente una vez. Error: Rollback y devolver la misma
identidad si rollback no falla; errors.Join si falla, ignorando sql.ErrTxDone como
limpieza ya finalizada. Panic/Goexit: defer con flag, sin recover, Rollback y
propagación de terminación. No existe canal de retorno para informar fallo de
rollback durante panic/Goexit; se documenta, sin logger/callback oculto.
Los panics de drivers pueden sustituir la terminación original: no se esconden.

Un Commit fallido conserva su causa y puede requerir rollback de limpieza;
no se afirma que el fallo pruebe ausencia de efectos. database/sql no permite
clasificar con certeza genérica todos los resultados de Commit. No se traducen
errores de Begin/query/callback a incertidumbre.

PROPUESTA PARA APROBAR: exponer CommitError{Cause error, OutcomeUnknown bool},
Error() fijo y Unwrap() de Cause; Is reconoce ErrCommitOutcomeUnknown solo cuando
OutcomeUnknown. ErrTxDone/contexto comprobado antes de intentar Commit es conocido;
si Commit se intentó y falla, estado desconocido conservador, salvo evidencia
explícita del driver. Esta política no afirma que todo error de commit realmente
haya producido efectos. Alternativa: clasificador explícito de commit inyectado,
que añade API y complejidad. El arquitecto debe elegir antes del código; no habrá
clasificador universal basado en texto, retry automático o falsa certeza.

Nested/savepoints: no API propia. Un *sql.Tx no es un Pool; no se guarda sesión
transaccional en ctx. Abrir otro Tx sobre el mismo Pool desde el callback es otra
transacción independiente (puede agotar el pool), no nesting detectable. El módulo
no promete rechazar una recursión que no puede detectar sin estado oculto.

## 3. postgres y mysql

Paquetes postgres y mysql. Dependencias propuestas: atomic + driver respectivo.
No importan health: Pool.Check satisface health.Checker estructuralmente.
No importan logging/config/resilience. Queries ordinarias usan Pool.DB().

```go
func DefaultConfig() Config
func (Config) Validate() error
func Connector(Config, Dependencies) (driver.Connector, error)
func Open(context.Context, Config, Dependencies) (*atomic.Pool, error)
type Dependencies struct { TLSConfig *tls.Config } // opcional, se clona
```

Config local en cada backend: DSN string; Host string; Port int; Database string;
Username string; Password string; Pool atomic.Config; ConnectTimeout time.Duration;
TLSMode string. MySQL añade Flavor string, Charset string y Timezone string.
Postgres añade Schema string. Defaults: Host/Database/Username/Password/DSN vacíos,
Port5432/3306, Pool=atomic.DefaultConfig, ConnectTimeout5s, TLSMode verify-full;
MySQL Flavor mysql, Charset utf8mb4, Timezone UTC; Schema vacío.

DSN XOR campos estructurados debe cerrarse sin heurísticas de presencia: propuesta
DSN permite los defaults de Port/TLSMode/Charset/Timezone, rechaza Host/Database/
Username/Password/Schema no vacíos y TLSConfig no nil; en modo DSN esos defaults
no modifican el DSN. Se valida que el DSN exprese toda la seguridad/configuración
necesaria. Alternativa preferible por simplicidad: quitar DSN y aceptar solo
campos estructurados; es ruptura del contrato local y requiere aprobación.

PROPUESTA recomendada: campos estructurados solamente en primera iteración,
sin CAFile/CertFile/KeyFile ni proveedor de credenciales. El caller prepara y
presta TLSConfig; el módulo lo clona. Connector no lee archivos, credenciales,
PGSERVICE/PGPASSFILE o entorno. Esto sustituye explícitamente el DSN/archivos TLS/
credentials provider descritos por el contrato local, no los retira silenciosamente.
Si se conservan, hay que aprobar su ownership/I/O y precedencia antes del código.

TLS: verify-full verifica cadena y hostname; require cifra sin verificar identidad
(solo opt-in explícito), disable desactiva TLS. Postgres verify-ca valida cadena
sin hostname. Certificados cliente completos, ServerName coherente y configuración
TLS sin contradicciones. No TLSConfig global ni mysql.RegisterTLSConfig global.

pgx v5.11.0 stdlib.GetConnector usa ConnConfig; ParseConfig tiene defaults de PG*,
service/passfile. Debe demostrarse una construcción sin esas lecturas con código
instalado, sin modificar os.Environ. Si pgx impide construir ConnConfig válido sin
pasar por su parser, parar y proponer frontera concreta; no prometer aislamiento
por rellenar después los campos. Ese punto sigue ABIERTO en esta propuesta.

MySQL Flavor se valida antes de abrir; no autodetecta ni afirma que un servidor
sea MariaDB por configurar Flavor. Propuesta mínima:

```go
type CapabilitySet struct { Placeholder string; Returning bool }
func Capabilities(flavor string) (CapabilitySet,error)
```

mysql: Placeholder="?", Returning=false. mariadb: Placeholder="?", Returning=false
como contrato portátil conservador (NO significa que ninguna versión de MariaDB
soporte RETURNING). Sin upsert universal, SQL generado ni aislamiento ficticio.
Postgres puede exponer la misma forma LOCAL con Placeholder="$n", Returning=true;
no se comparte tipo en atomic. Selección de versiones de motores soportados
pendiente de prueba; capacidad no debe implicar sintaxis idéntica en ambos.

## 4. sqlite — D56.9 conservada

Módulo modernc.org/sqlite + atomic, sin CGO. Propuesta:

```go
type Config struct {
    Path string             // requerido, archivo o ":memory:"
    ReadOnly bool           // Dfalse
    TxLock string           // Dimmediate; immediate|deferred|exclusive
    BusyTimeout time.Duration // D5s, >=0, aplicado a cada conexión
    Pool atomic.Config
}
func DefaultConfig() Config
func (Config) Validate() error
func Connector(Config) (driver.Connector,error)
func Open(context.Context,Config) (*atomic.Pool,error)
```

Default Pool.MaxOpen=1 y MaxIdle=1. Writable requiere MaxOpen=1 (se rechaza otro
valor, no se corrige). ReadOnly requiere TxLock=deferred; el caller abre un segundo
pool con ReadOnly=true, TxLock=deferred y MaxOpen explícito para lectura paralela.
ReadOnly no se simula con PRAGMA de una sesión aislada: debe aplicarse en apertura.
No se crea automáticamente ese segundo pool ni se comparten sus cierres.

Se propone excluir URI arbitrario y pragmas libres en Path, validar ruta literal;
para :memory: exigir MaxOpen=1 y rechazar ReadOnly. Dos pools :memory: no comparten
base. Archivo temporal es la prueba del reader/writer separado. No activar WAL
ni foreign_keys silenciosamente: política pendiente del arquitecto, antes de
congelar Config. BusyTimeout/TxLock requieren comprobar opciones reales de la
versión modernc elegida, por conexión y sin registry global de hooks.

## 5. Conversión, independencia y evidencia de aceptación

No se modifica confmigrate durante esta fase. Propuesta futura de mapeo:
max_open_connections→pool.max_open; max_idle_connections→pool.max_idle;
conn_max_lifetime→pool.max_lifetime; conn_max_idle_time→pool.max_idle_time;
timeout→pool.operation_timeout (ruptura: no limita DBTX nativo); driver postgres/
pgx/mysql/sqlite selecciona backend explícito y MariaDB Flavor. Driver desconocido
es error sin imprimir el valor. DSN no se parsea para inventar campos si se aprueba
el recorte estructurado: conversión manual requerida, sin publicar credenciales.
EnableLogging/WithResilience/Resilience no se descartan sin aviso y decisión del
caller. sql_clients de GORM queda para L12. Falta decidir discriminante de backend
bajo sql.instances para L20; no introducirlo furtivamente en atomic.Config.

Por módulo: fila unreleased/-/production, go.work y minimal/composed. atomic sigue
stdlib-only también en tests, con driver.Connector de prueba implementado con
stdlib; integración con drivers en harness independiente catalogado. Fixtures
sqlc reales, no fakeQueries presentado como generación real. PostgreSQL/MySQL/
MariaDB con versiones explícitas y loopback efímero; SQLite CGO_ENABLED=0 con
memoria y archivos, más pool lector. No servicio iniciado en diseño.

Perfil completo atomic y pools/lifecycle: race/count10 default/1, vet, stress
acotado, fuzz de Config/secuencias y benchmarks b.Loop/benchmem contra nativo.
Pruebas gates liberables, cancelación, fallos parciales, panic/Goexit y commit
incierto; ninguna prueba de motor omitida cuenta como aceptación. Guards y
consumidores offline, check/guides y checks raíz conforme al prompt. E1 diseño
pendiente, E2–E5 no ejecutados para módulos nuevos; E6 D56.5/L21, E7 diferido.

## Decisiones previas, resueltas por aprobación de las recomendaciones

1. Atomic: defaults y StartupTimeout; mantener Borrow sin Config o cambiar firma.
2. CommitError/OutcomeUnknown conservador frente a clasificador explícito; reconocer
   los límites de detección de nested y de informar cleanup durante panic/Goexit.
3. Backend Config: aprobar campos estructurados sin DSN/archivos/credentials provider,
   o conservar esos caminos con un contrato completo de precedencia e I/O.
4. Resolver construcción pgx sin lectura implícita de PG*/service/passfile.
5. Aprobar versiones exactas nuevas de go-sql-driver/mysql y modernc/sqlite después
   de revisar sus fuentes; no actualizar las dependencias existentes.
6. Aprobar CapabilitySet portátil y su alcance por versiones de motores.
7. SQLite: política de WAL/foreign_keys, gramática Path y BusyTimeout por conexión.
8. Discriminante de backend para sql.instances y conversiones no automáticas de DSN.

Las recomendaciones anteriores recibieron aprobación explícita del usuario. No se interpreta el silencio como aprobación de cambios adicionales.

## Precisiones previas — 2026-11-23, aprobadas

D59 principal aprobado por el usuario. Versiones propuestas nuevas:
go-sql-driver/mysql v1.10.2 (go.mod Go1.24; edwards25519 v1.2.0) y
modernc.org/sqlite v1.63.0 (go.mod Go1.26; libc v1.80.1). Fuentes:
https://github.com/go-sql-driver/mysql/releases/tag/v1.10.2
https://raw.githubusercontent.com/go-sql-driver/mysql/v1.10.2/go.mod
https://gitlab.com/cznic/sqlite/-/raw/v1.63.0/go.mod
Las versiones fueron aprobadas e incorporadas solo a los módulos nuevos; las pruebas ejecutadas están en RELEASE_NOTES.
No usar go get -u; conservar dependencias existentes y revisar el grafo seleccionado.

Hallazgo pgx/v5 v5.11.0 instalado: pgconn.ParseConfigWithOptions llama
incondicionalmente defaultSettings() y parseEnvSettings(). ConnStringAllowedKeys
solo filtra el argumento, explícitamente no el entorno. pgx.ConnConfig y
pgconn.Config contienen createdByParseConfig privado; ConnectConfig exige que el
config haya pasado por el parser. GetConnector no elimina esa exigencia.
No existe construcción pública estrictamente sin leer PG* con esta versión.
No se aprueba rellenar después campos y afirmar que no hubo lectura.

Recomendación de enmienda D59: Dependencies.ConnConfig *pgx.ConnConfig requerido,
construido explícitamente por la aplicación fuera del módulo; se copia y se
sobrescriben las políticas aprobadas de Config/TLS, limpiando fallbacks/runtime
params ajenos a la configuración. El módulo no llama al parser ni lee PG*;
la aplicación conserva la responsabilidad de cómo creó el config, incluyendo
lecturas previas del SDK. Esto introduce dependencia pública nativa, no un fork
ni globals. La Config de campos estructurados deja de ser suficiente por sí sola:
ese cambio de Dependencies fue aprobado antes de implementarlo. Si se exige
construcción autónoma estricta, se necesita soporte upstream del parser con
fuentes explícitas de defaults/entorno/archivos; queda bloqueado en v5.11.0.
No alterar entorno, usar unsafe, parchear SDK, subprocess o inicialización global.


## Aprobación recibida
2026-11-23: usuario aprueba recomendaciones D59, mysql v1.10.2, modernc/sqlite v1.63.0 y ConnConfig pgx inyectado. Comienza implementación. No se reabren estos puntos.

### Precisión UTC aprobada
El usuario aprueba aceptar solo Timezone="UTC" en L11, sin normalización. Se usa
time.UTC; no time.LoadLocation ni lectura de archivos de zonas. Ampliación futura
mediante ubicación explícita inyectada requerirá decisión pública posterior.
