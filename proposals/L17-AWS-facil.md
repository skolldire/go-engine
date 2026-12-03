# L17 · AWS fácil

Propuesta para aprobación antes de implementar 17.1.

## Alcance de 17.1

El consumidor comprobado es `example/test/aws_test.go`, que crea una cola
de prueba, envía un mensaje y lo recibe. El resto del código examinado
configura clientes. 17.1 entrega `aws/core`, `aws/queue` y el provider
`engine/providers/aws/queue`, con un ejemplo de envío y procesamiento.
La prueba de integración aprovisiona la cola antes de ejecutar el caso
de uso. La guía de `CreateQueue` apunta a infraestructura como código y
muestra el aprovisionamiento local para tests.

## Contrato inicial

```go
// aws/core
type Config struct {
    Region   string
    Endpoint string
    Timeout  time.Duration
}
func DefaultConfig() Config
func Load(context.Context, Config) (*Session, error)

// aws/queue
type Config struct {
    Name            string
    MaxMessageBytes int
}
func DefaultConfig() Config
func New(*core.Session, Config, Dependencies) (*Client, error)
type Queue interface {
    Send(context.Context, []byte, map[string]string) (string, error)
    Consume(context.Context, func(context.Context, Message[[]byte]) error, ConsumeOptions) error
}
func SendJSON[T any](context.Context, Queue, T, map[string]string) (string, error)
func ConsumeJSON[T any](context.Context, Queue, func(context.Context, Message[T]) error, ConsumeOptions) error
```

`Message[T]` contiene ID, Body, Attributes y ReceiveCount. El constructor
vincula una instancia a un nombre. El provider recibe el alias configurado
y selecciona `aws.queue.instances.<alias>`. El valor `name` designa la cola
física. El cliente resuelve la URL en el primer uso y cachea resoluciones
exitosas. Una respuesta inequívoca de cola inexistente invalida la entrada.
Las credenciales y región usan la cadena estándar cuando se omiten.
`Endpoint` permite apuntar a AWS Emulator con credenciales de prueba provistas
por el entorno. Una sesión comparte la configuración entre servicios.
Los tipos SDK quedan detrás de la implementación y de `Client.Raw()`.

```go
session, err := core.Load(ctx, core.DefaultConfig())
if err != nil { return err }
q, err := queue.New(session, queue.Config{Name: "pedidos"}, queue.Dependencies{})
if err != nil { return err }
_, err = queue.SendJSON(ctx, q, pedido, nil)
```

Se propone que el límite cero en `MaxMessageBytes` use el valor por defecto,
con un límite conservador de 256 KiB para cuerpo y atributos. El tiempo
por solicitud se limita con context, incluido el long polling. Los valores
inválidos retornan `ConfigError`. Los errores operativos permiten
`errors.Is` con ErrNotFound, ErrAlreadyExists, ErrAccessDenied, ErrThrottled,
ErrInvalidInput y ErrTimeout. El texto público identifica la operación y
el recurso. `Unwrap` conserva la causa y la cancelación original.

El procesamiento borra cada mensaje solo tras éxito del handler. Un error
de handler o JSON conserva el mensaje para reentrega y posterior DLQ según
la política configurada en SQS. Un heartbeat mantiene la visibilidad de
trabajos activos. Se admite trabajo antes del receive. La cancelación
detiene la recepción y espera a los handlers que honran el context. La
entrega puede duplicarse. El fake comparte el contrato Go y los tests de
AWS Emulator verifican recepción, ack y reentrega.

Los reintentos de `retry` se inyectan en composición. El SDK realiza un
intento por llamada de la API simple, y se propone aplicar el decorador
solo a operaciones seguras para repetir. Un envío que pudo completarse
debe tratarse como resultado ambiguo. La concurrencia de Consume recibe
un puerto de admisión, con un adaptador para concurrency en el provider.
Los servicios importan su base aws/core. La composición cablea retry,
logging, métricas y breaker con client.Middleware.

## Siguientes superficies

| Fase | Módulo | API objetivo |
|---|---|---|
| 17.2 | queue | SendBatch con resultados por entrada y soporte FIFO con grupo y deduplicación |
| 17.2 | storage | Storage vinculado a bucket. Put, Get, Delete, Exists, List, PresignGetURL y PresignPutURL. PutJSON y GetJSON como funciones genéricas |
| 17.2 | pubsub | Publisher por nombre con Publish y atributos string, más SMS |
| 17.2 | secrets | Secrets.Get y GetJSON genérico con TTL configurable, SSM como primera fuente |
| 17.3 | table | Table[T] con claves por tags, CRUD, Update parcial, Query iterado y Transaction |
| 17.3 | mail | Mailer.Send con Email de Go, adjuntos y plantillas opcionales |
| 17.3 | auth | SignUp, SignIn, Refresh, MFA y ValidateToken con auth/jwt en composición |
| 17.3 | function | Invoke[Req, Resp] por nombre |

List y Query usan `iter.Seq2[T, error]`. Las funciones genéricas de
paquete permiten inferir tipos de entrada y especificar tipos de salida
con Go 1.27. Cada fase agrega sus providers, fakes, guías por identificador
y comprobación de superficie exportada en el harness.

- [Amazon SQS visibility timeout](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html)
- [Configure the AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html)
- [AWS SDK for Go v2 retries and timeouts](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-retries-timeouts.html)
