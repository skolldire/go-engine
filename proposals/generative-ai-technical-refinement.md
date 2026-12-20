# Refinamiento técnico de go-engine para IA generativa empresarial

**¿Basta cambiar el identificador?** Para texto, conversación, streaming, herramientas y adjuntos compatibles, sí, si ambos destinos aceptan la misma ruta, roles, parámetros, límites y políticas. Para JSON en Bedrock ambos deben admitir la selección de herramienta que el adaptador fuerza. Para embeddings de Bedrock el código admite un único identificador. Cambiar de espacio vectorial requiere migrar los datos. El mismo binario puede leer configuración nueva al arrancar. Un cliente ya construido conserva su configuración. La recarga transparente y la equivalencia de calidad siguen pendientes de demostración.

[Decisiones](#decisiones) · [Evidencia](#evidencia) · [Diseño](#diseño) · [Portabilidad](#portabilidad) · [Catálogo](#catálogo) · [Trazabilidad](#trazabilidad) · [Inventario](#inventario) · [Comparaciones](#comparaciones) · [Verificación](#verificación) · [Discusión](#discusión)

## Decisiones

| ID | Problema y consumidor | Recomendación frente a alternativa | Garantía, límite y comprobación |
|---|---|---|---|
| [G1](#g1) | Facturas, errores solapados y JSON | Documentar precedencia y probar adaptadores antes de crear Generate | Rechazo o truncamiento impiden corrección automática. Capturar conteo y clase |
| [G2](#g2) | Sustitución de modelos y middleware de turnos | Mantener constructores simples y validar destinos opcionalmente | Paridad de políticas por ruta. Probar A/B y registrar envíos |
| [G3](#g3) | El ejemplo RAG junta dos modelos en un cliente | Inyectar dos puertos ya existentes frente a crear un cliente universal | Dos IDs observables y migración de índices por generación |
| [G4](#g4) | El ejemplo valida pertenencia de la cita | Demostrar autorización y abstención en la aplicación | Ningún fragmento ajeno llega al modelo. Medir respaldo aparte |
| [G5](#g5) | Un ID de herramienta correlaciona un turno | Componer registro de intención y conciliación | Evitar repetir un efecto incierto. Probar pérdida de respuesta |
| [G6](#g6) | Cuotas y telemetría de intentos | Componer límites y medir en el transporte | Atribución de consumo observado. Uso ausente permanece desconocido |
| [G7](#g7) | Interoperabilidad sin demanda compartida acreditada | SDK oficial en el borde y ejemplo opcional | Verificar cambios de permisos tras reconexión |
| [G8](#g8) | Fixtures deterministas y calidad real | Harness independiente del runtime | Comparación pareada con corpus reservado y revisión humana |

## Evidencia

Rama local `feature/improve-for-generative-AI`, HEAD `2aa79f61beea92f3d03f0a4623f7df10c1566530`. El diff de commits respecto del [diagnóstico](generative-ai-technical-analysis.md) está vacío. Al iniciar solo figuraba ese informe sin seguimiento. No hay cambios atribuibles a código, versiones o funcionalidades posteriores. Las precisiones siguientes proceden de revisar rutas y consumidores. No se encontró `go-engine-ia-generativa.md` en la búsqueda local. Se usan los requisitos suministrados en la conversación y los 30 identificadores del diagnóstico. Una variante externa de ese archivo queda por cotejar.

Los enlaces internos de código corresponden a ese HEAD. Se distingue inspección estática, pruebas actuales en [Verificación](#verificación), hechos de fuentes enlazadas y propuestas de diseño. Los escenarios de aceptación son propuestas salvo ejecución explícita. Las observaciones de productos provienen de copias vecinas y se indican con rutas relativas a cada producto, disponibles para sus respectivos equipos.

- **invoice-intake** `da7bd4b`, `worker-lambda/internal/adapter/llm/classifier.go:56–93`. Serializa datos separados del sistema, configura cero u omisión, reintenta una vez por ErrInvalidResponse y usa timeout por llamada. `invoice-api/internal/adapter/dynamo/store.go:143` usa ApplyOnceWithOptions.
- **payout-router** `9cdbfdc`, `dispatcher/internal/adapters/psphttp/resilience.go:99–104` y `reconciler/internal/adapters/psphttp/gateway.go:96`. WithRetryAfter y Wrap ya resuelven espera y clasificación inyectada. El PSP decide si una orden sigue incierta mediante evidencia del destino.
- **einvoicing-svc** `f0525c1`, `service/internal/adapters/s3/store.go:50,135` y `service/internal/adapters/signing/vault.go:39`. PutIfAbsent, PresignGetVersionURL y CreateImmutable demuestran identidad estable, recuperación y versiones sin colocar reglas fiscales en go-engine. Ninguno de estos productos fue ejecutado.

Las reglas aplicables se documentan en [CLAUDE](../CLAUDE.md), [política de compatibilidad](../COMPATIBILITY.md), [publicación](../RELEASING.md), [ADR](../docs/adr/README.md) y [modularización](../docs/modularization.md). El catálogo gobierna los módulos, cada adaptador conserva su independencia del motor y los cierres pertenecen al ensamblaje. [CI](../.github/workflows/ci.yml) e [integración](../.github/workflows/integration.yml) usan selección por impacto. La evidencia de esta revisión tiene un alcance más reducido que esos workflows.

## Diseño

### Configuración e inyección

El provider [Open](../engine/providers/aws/bedrock/provider.go) parte de DefaultConfig y decodifica una instancia mediante [DecodeInstance](../engine/config.go). [New](../aws/bedrock/bedrock.go) recibe Config por valor, conserva la sesión y construye el cliente nativo. [llm/bedrock.New](../llm/bedrock/bedrock.go) conserva el puntero al adaptador. El motor carga la configuración con `engine.Load` y gestiona el cierre de recursos con [`engine.Stack`](../engine/stack.go). El ejemplo [assembled-app](../examples/assembled-app/app.go) muestra carga inicial, sesión y segunda carga con resolver.

Fragmentos ilustrativos con firmas inspeccionadas, sin compilación de estos fragmentos. Los alias awsbr, br, named y yaml corresponden a aws/bedrock, llm/bedrock, engine/providers/aws/bedrock y config/yaml. La aplicación proporciona ctx, sesión ya configurada y sistema de archivos.

```yaml
aws:
  bedrock:
    instances:
      invoices:
        model_id: "<modelo-o-perfil-A>"
        max_tokens: 1024
```

```diff
-        model_id: "<modelo-o-perfil-A>"
+        model_id: "<modelo-o-perfil-B>"
```

```go
// YAML y ensamblaje opcional mediante engine.
func fromFile(ctx context.Context, fsys fs.FS, s *core.Session) (llm.StructuredProvider, error) {
    cfg := yaml.DefaultConfig()
    cfg.Path = "app.yaml"
    source, err := yaml.New(cfg, yaml.Dependencies{FS: fsys})
    if err != nil { return nil, err }
    snap, err := engine.Load(ctx, engine.DefaultConfig(),
        engine.Dependencies{Sources: []config.Source{source}})
    if err != nil { return nil, err }
    client, err := named.Open(ctx, snap, s, named.Config{Instance: "invoices"})
    if err != nil { return nil, err }
    return br.New(client)
}

// Inyección directa. El llamador obtiene id de configuración externa.
func injected(s *core.Session, id string) (llm.StructuredProvider, error) {
    client, err := awsbr.New(s, awsbr.Config{ModelID: id, MaxTokens: 1024})
    if err != nil { return nil, err }
    return br.New(client)
}

// Adaptador del consumidor, idéntico para A y B.
func classify(ctx context.Context, p llm.StructuredProvider, req llm.Request[Invoice]) (Invoice, error) {
    zero := 0.0
    r, err := llm.ConverseJSONWithUsage(ctx, p, req, llm.GenerationOptions{Temperature: &zero})
    if err != nil { return Invoice{}, err }
    return r.Value, nil
}
```

Sin engine, [config.New y Snapshot.Decode](../examples/rag/main.go) permiten cargar la estructura propia y pasar el ID a injected. Si se exige omitir temperatura en B, el ejemplo con cero obligatorio deberá rechazar B o cambiar la política explícitamente. La interfaz de dominio puede limitarse a Classify con tipos propios.

**Precedencia propuesta.** La aplicación elige una fuente principal por instancia. Para archivos, partir de defaults, aplicar YAML base, perfil, SSM o AppConfig y finalmente variables permitidas. Declarar orden al construir Sources y probar colisiones. Resolver referencias sensibles mediante Secrets Manager tras cargar región y credenciales de arranque. Si se inyecta una configuración completa, elegirla explícitamente o rechazar conflicto con la instancia YAML. Aceptar opciones de solicitud solo dentro de límites obligatorios. Validar el resultado efectivo al final. La lista es una convención recomendada, no una precedencia global automática. Para rotar credenciales usar el proveedor renovable del transporte o reconstruir la generación si se capturó una clave estática.

**Ceros y límites observados.** Bedrock usa 256 tokens y 1024 dimensiones si la configuración vale cero. ChatRequest.MaxTokens es int32, por lo que cero y omisión coinciden. GenerationOptions usa punteros, permite temperatura 0–1 y rechaza tokens negativos. Bedrock estructurado y turnos rechazan un límite explícito de cero. OpenAI chat omite el cero del entero. La configuración de instancia AWS no declara temperature. Validar el esquema de configuración para impedir que una clave mal colocada parezca aplicada. [Chat](../llm/chat.go) · [Opciones](../llm/structured.go) · [Turnos Bedrock](../llm/bedrock/turn.go) · [Chat OpenAI](../llm/openai/chat.go)

### Arquitectura observada y propuesta

```mermaid
flowchart LR
  App[Aplicación] --> E[engine.Load y provider Open]
  E --> AWS[aws/bedrock]
  App --> AWS
  App --> B[llm/bedrock]
  B --> AWS
  B --> L[llm]
  O[llm/openai] --> L
  T[llm/otel] --> L
  AWS --> SDK[Bedrock Runtime]
  App --> V[vector.Store]
  PG[pgvector] --> V
  S[vector/s3] --> V
```

```mermaid
flowchart TD
  R[Requisitos por operación] --> C[Validar destino y codec]
  E[Evidencia vigente] --> C
  C -->|Incompatible o desconocido obligatorio| X[Diagnóstico sin envío]
  C -->|Válido| P[Fijar generación y ruta]
  P --> Q[Autorizar y reservar cuota compartida]
  Q -->|Denegado| D[Detener]
  Q -->|Admitido| I[Intento físico instrumentado]
  I -->|Fallo seguro y presupuesto| C
  I -->|Fragmento visible| S[Continuar o cerrar parcial]
  I -->|Final| F[Validar salida y conciliar uso]
```

## Portabilidad

A y B son destinos hipotéticos de la misma región R y perfil autorizado P o modelos directos. E? significa que el modelo físico efectivo queda pendiente. El resumen de [Bedrock](../aws/bedrock/chat.go) hereda el ID solicitado. No permite inferir la región efectiva de procesamiento. Para cada fila validar en fixture el request A/B y en integración voluntaria la disponibilidad real, permisos, límites y residencia. R indica reconstruir el cliente, normalmente mediante reinicio, sin recompilar si el valor es externo. M4 es una alternativa propuesta. Las clasificaciones suponen que se preservan todos los requisitos indicados.

| Operación | Solicitado / efectivo | Perfil y región | Contrato y parámetros | API y alternativa | Cambio requerido | Reinicio | Evidencia y pendiente |
|---|---|---|---|---|---|---|---|
| Texto | A→B / E? | P,R | Rol usuario, tokens, temperatura | Converse o Chat Completions según adaptador | Solo identificador | R | Chat, probar límite |
| Conversación | A→B / E? | P,R | Sistema, historial, ventana | Converse, conservar roles | Solo identificador | R | Chat, medir ventana |
| Streaming | A→B / E? | P,R | Deltas, parada y uso | ConverseStream o SSE compatible | Solo identificador | R | Stream, probar cierre |
| JSON validado | A→B / E? | P,R | Esquema y herramienta forzada | Converse Any | Solo identificador si ambos admiten Any | R | G1, verificar subconjunto |
| JSON nativo obligatorio | A→B / E? | P,R | Restricción durante generación | outputConfig.textFormat o codec nativo | Adaptador necesario en ruta Bedrock actual | Nuevo binario si falta codec | M5, destino real pendiente |
| Herramientas | A→B / E? | P,R | IDs, esquema y resultados | CompleteTurn / Converse | Solo identificador con sesión portable | R | G5, comprobar afinidad |
| Herramientas en stream | A→B / E? | P,R | Índices y argumentos parciales | StreamTurn / ConverseStream | Solo identificador con deltas compatibles | R | G5, prueba intercalada |
| Imagen | A→B / E? | P,R | JPEG, PNG, WebP, GIF inline | Turnos, URL HTTPS solo en ruta OpenAI compatible | Solo identificador para bytes compatibles | R | Validar MIME y tamaño |
| PDF | A→B / E? | P,R | Texto acompañante en Bedrock, nombre inline en OpenAI | Turnos | Solo identificador bajo contrato común | R | PDF real pendiente |
| URI S3 directa en turno Bedrock | A→B / E? | P,R | Referencia y permiso | Resolver bytes fuera o ampliar codec | Adaptador necesario para URI directa | Según integración | Bedrock rechaza URI |
| Audio, video, TTS o imagen generada por puerto de texto | A→B / E? | P,R | Entrada/salida especializada | Servicio dedicado o nuevo puerto | Incompatible con puerto actual | Según adaptador | Calificar modalidad |
| Embedding individual | Titan V2→otro / E? | R | Texto, dimensión 256/512/1024 | InvokeModel específico | Adaptador necesario para otro formato | R y migración | G3 |
| Lote Titan | Titan V2→otro / E? | R | Serie de N textos, mismo espacio | N InvokeModel | Incompatible mezclar índices | R y migración | G3, fallo parcial |
| Lote OpenAI compatible | A→B / E? | Endpoint configurado | EmbeddingModel, orden y dimensión | Endpoint embeddings | Configuración adicional e índice si cambia espacio | R | Probar orden y dimensión |
| Perfil o proveedor diferente | A→B / E? | P2,R2 | Autenticación, residencia y política | Adaptador instalado o codec nuevo | Configuración adicional o adaptador necesario | R | Verificar permisos y rutas |

### M1–M6

Las decisiones siguientes son propuestas. Su adopción avanzada debe poder desactivarse conservando los constructores históricos. Una restricción obligatoria de seguridad sigue vigente durante cualquier reversión.

| ID | Hecho y alternativa | Garantía propuesta y error observable | Aceptación, riesgo y reversión |
|---|---|---|---|
| M1 | New valida sintaxis. Un catálogo cerrado envejece. | Resolver opcional en el borde por proveedor, fabricante, revisión, despliegue/perfil, región, identidad autorizada, protocolo y operación. Registrar origen, fecha y caducidad por capacidad. | Modelo nuevo con codec conocido y evidencia vigente funciona sin publicar. Evidencia parcial, contradictoria o vencida queda desconocida. Revertir evidencia por versión válida. ¿Quién la mantiene? |
| M2 | Temperatura y tokens tienen presencia distinta según API. | Conservar omitido, cero y valor. Rechazar cambios obligatorios de rol, contexto, herramientas o esquema. Top-p, top-k, stop sequences y razonamiento requieren extensión nativa si el puerto no los expresa. | Capturar peticiones con cero, positivo, omitido y opciones excluyentes. Ajuste opcional exige política y diagnóstico. Volver al mapeo comprobado. |
| M3 | Construcción local no prueba acceso. | Validar estáticamente, luego metadatos opcionales y por solicitud tamaño, contenido y límites. Readiness lee estado validado. Un probe pagado requiere autorización. | Modelo inválido, perfil incorrecto, permiso faltante, esquema inválido y exceso de tamaño deben identificar campo y operación. Diferenciar desconocido de denegado. Conservar cliente válido. |
| M4 | Config copiada, sin recarga transparente. | Reconstrucción de aplicación o publicación opcional por generación. Rechazar C inválido sin publicar. | Mantener stream A mientras B recibe tráfico, rechazar C, volver a A y verificar con race y contadores de cierres. ¿Se justifica por frecuencia de rotación? |
| M5 | El código fija ruta por operación. | Elegir codec antes de transmitir. Converse y ConverseStream para mensajes. InvokeModel e InvokeModelWithResponseStream necesitan encoder, decoder, límites y semántica de fin verificables. | Capturar cada ruta. Modelo solo-texto o codec desconocido con JSON obligatorio produce error sin envío. Volver a estrategia autorizada previa. |
| M6 | Fallback se compone fuera del adaptador. | Lista finita elegible por permisos, residencia, calidad, guardrails y cuota. Deadline global, destinos visitados y registro de intentos. | 429 y 503 solo según política. Cancelación, denegación, efecto incierto o fragmento visible detienen reenvíos. Desactivar destinos alternativos sin cambiar el puerto. |

**Procedencia.** El codec determina qué puede serializar la biblioteca. Los metadatos oficiales aportan las capacidades que declaran. La configuración puede restringirlas. Una evidencia específica y vigente de perfil puede acotar la del modelo base. Contradicción sin resolver significa desconocido. Una denegación comprobada bloquea la ruta. Un permiso insuficiente para consultar metadatos deja indeterminado el permiso de inferencia. Mantener el estado triple privado al adaptador mientras no haya dos consumidores que necesiten intercambiarlo. El modo básico conserva la selección directa. [GetFoundationModel](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_GetFoundationModel.html) · [Perfiles](https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html)

```mermaid
sequenceDiagram
  participant S as Servicio
  participant G as Generaciones
  participant A as Cliente A
  participant B as Cliente B
  S->>G: Adquirir referencia A
  S->>A: Abrir stream
  G->>B: Construir y validar B
  G->>G: Publicar B y retirar A de admisión
  S->>B: Nueva operación
  G->>G: C inválido, conservar B
  A-->>S: Terminar y liberar referencia
  G->>G: Cerrar recursos propios drenados
  G->>G: Revalidar A y publicar nueva generación
```

Adquirir referencia y registrar uso bajo la misma sincronización para impedir cierre entre lectura y adquisición. Un puntero atómico solo resuelve publicación. Fijar sesión para herramientas pendientes o migrar explícitamente. Etiquetar generación en diagnóstico por réplica, detectar divergencia y poner límite de drenaje con cancelación cooperativa. Renovar primero credenciales y validar el candidato. Evitar cerrar transportes compartidos que pertenecen al llamador. Una revocación urgente cancela operaciones afectadas según política. [Stack](../engine)

## Catálogo

Estas fichas y las tablas de aceptación y propiedad forman los borradores de ADR pendientes de revisión. Cada ficha explicita un límite, una alternativa, su reversión y evidencia que cambiaría la recomendación. Los casos M y 3.x asociados detallan cómo comprobarla.

### G1

**Extender la calificación del contrato estructurado.** En Bedrock, [toolPayload](../aws/bedrock/bedrock.go) exige tool_use, un único resultado de nombre esperado y rol assistant. [ConverseStructured](../llm/bedrock/bedrock.go) une el error de respuesta inválida con ErrTruncated o ErrFiltered según el motivo. [conversationError](../llm/bedrock/chat.go) conserva ErrInvalidResponse. Por inspección, un consumidor que pruebe primero ErrInvalidResponse, como el clasificador de facturas, puede repetir incluso una respuesta filtrada. Es un riesgo deducido, pendiente de reproducción integrada. [OpenAI readStructured](../llm/openai/openai.go) clasifica truncamiento, filtro y rechazo directamente.

**Cambio mínimo.** Probar y documentar que cancelación, denegación, filtrado, rechazo, truncamiento y efecto incierto prevalecen sobre errores genéricos. La aplicación solo corrige una respuesta inválida recuperable si su política lo autoriza. Mantener las causas existentes para preservar errors.Is. Si dos consumidores repiten la lógica, evaluar un clasificador de resultado principal, separado del permiso de retry. Probar un fixture con stop max_tokens y otro con guardrail_intervened. Cada uno debe producir una sola llamada bajo esa política. Revisar la recomendación si los proveedores convergen en clases excluyentes.

| Resultado | Contrato observado o propuesto |
|---|---|
| Entrada, configuración, esquema inválido | ConfigError y ErrInvalidInput, validar antes del envío. Distinguir campo y causa segura |
| Capacidad ausente o parámetro incompatible | ErrUnsupported. La detección Bedrock de ciertas ValidationException depende de texto en inglés. Evitar usar ese texto como evidencia estable |
| Evidencia insuficiente | Diagnóstico propuesto de M1, separado de incompatibilidad y denegación |
| Salida inválida | ErrInvalidResponse, distinguir internamente sintaxis, esquema y validador. El consumidor descarta Value ante error |
| Truncamiento, rechazo y filtro | ErrTruncated, ErrRefused y ErrFiltered cuando se informen. Chat puede exponer FinishReason sin la semántica estricta de JSON |
| Parcial | Registrar en el consumidor si ya se llamó a yield. Preservar la causa y descartar argumentos incompletos |
| Throttling y plazo | ThrottleError, ErrThrottled, ErrTimeout y causas context cuando existan. Cancelación del llamador detiene toda la composición |
| Transporte y uso ausente | Preservar causas inspeccionables en diagnóstico restringido. Ausencia de uso es estado de medición, compatible con una respuesta válida |

[ConverseJSONWithUsage](../llm/structured.go) compila esquema, verifica cuerpo hasta 64 KiB y ejecuta validación local y semántica. [Input](../llm/llm.go) acota prompt y sistema juntos a 64 KiB y esquema a 16 KiB. El proveedor directo entrega JSON crudo. El consumidor que necesita garantía tipada usa la función genérica. El camino OpenAI emite json_schema sin campo strict y permite JSONMode explícito con json_object y esquema en el prompt. Validar después asegura qué acepta el cliente, no qué puede generar el servidor. Para restricciones durante generación, comparar formato nativo, elección de herramienta específica y Any con una única definición. Calificar subconjunto del esquema por modelo y conservar validación local. Una política estricta descarta texto libre y degradación implícita. [Formato Bedrock](https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html)

### G2

**Componer validación opcional M1–M6.** El contrato del caso de uso declara una vez operación, garantías y opciones negociables. Resolver en el ensamblaje y pasar el puerto ya validado. Evita introducir una dependencia de control plane en el binario básico. Ejemplo hipotético `resolve(ctx, destination, requirements, evidence)` entrega un plan inmutable o diagnóstico. Mantener opciones privadas hasta contar con dos adaptadores que compartan semántica. Un catálogo obligatorio añade coste de arranque, permisos y caducidad.

**Diferencia observada.** [Chat y StreamText](../aws/bedrock/chat.go) pasan por [core.Call](../aws/core/call.go). [CompleteTurn y StreamTurn](../llm/bedrock/turn.go) usan Raw con timeout explícito y omiten el middleware de sesión de core.Call. Un contador o control instalado allí puede cubrir una ruta y quedar ausente en otra. Probar con un middleware contador y un transporte local que mida envíos. Unificar la envoltura solo tras probar que no agrega reenvíos, cambia errores o corta el stream anticipadamente. Mientras tanto, aplicar controles obligatorios por encima de todos los puertos y documentar el alcance de Raw. La optatividad permite volver al constructor actual. Una necesidad repetida de recarga en clientes ajenos a IA justificaría estudiar una pieza general.

### G3

**Separar generación e indexación en el ejemplo.** [examples/rag](../examples/rag/main.go) exige Embedder y StructuredProvider en un mismo valor. OpenAI configura dos modelos y endpoints. Bedrock usa solo cfg.Model para ambos. Si es generativo, [EmbedText](../aws/bedrock/embed.go) lo rechaza localmente. Si es Titan V2, falta un destino generativo independiente. La rama fixture devuelve una respuesta fija y no demuestra el camino Bedrock. La corrección mínima propuesta es inyectar `run(ctx, embedder, generator, store)` y dos instancias sobre la misma sesión. Validar con captura de InvokeModel para Titan y Converse para el segundo ID, además de integración voluntaria. El mismo cliente puede ocupar ambos parámetros si los soporta. Reversión mediante el ensamblaje anterior para destinos compatibles.

[Embed Bedrock](../llm/bedrock/embed.go) devuelve error indexado en texto, sin resultados previos, y suma tokens solo si se conocen todos. Un error en posición dos de tres detiene la serie. OpenAI usa [lote nativo](../llm/openai/embed.go). Para uso incremental, conservar índices originales, limitar memoria con lotes pequeños y persistir resultados completos antes de repetir fallidos. Si hay demanda de recuperación parcial, evaluar `EmbedItems(ctx, inputs) → resultados por índice y error de lote` como puerto adicional. Un servidor que falla el lote entero deja indeterminados los elementos. Nunca inferir éxito de una posición omitida. Comparar coste con subdivisión por aplicación.

Separar espacio (proveedor, modelo, revisión, dimensión, modalidad, normalización y preprocesamiento) de generación del corpus (fuente, versión y segmentación). Escribir generación separada, capturar cambios y borrados durante el backfill, verificar cobertura por clave, comparar recall y autorizaciones, conmutar consulta y encoder juntos, retener generación anterior al día para reversión y purgar según retención. Un perfil mutable sin versión verificable deja abierta la identidad del espacio.

### G4

**Ejemplo autorizado sobre Store.** El ejemplo limita a una fuente de colección policies, valida el ID devuelto por enum y pertenencia y hace panic sin resultados. Demuestra correlación. Para un asistente, definir un recuperador de aplicación que devuelva fragmentos con documento, versión, posición y ámbito. Restringir claves de upsert/borrado además del filtro de consulta. La igualdad en metadatos sirve a ámbitos simples. Una ACL compleja exige partición, consulta especializada o RLS. Evitar seleccionar globalmente y filtrar solo al final. [pgvector](../vector/pgvector/pgvector.go) usa sql.DB y DELETE por ID. Un SET LOCAL en otra transacción del pool no protege automáticamente esa consulta. Probar contexto de conexión y rol si se elige RLS.

```mermaid
flowchart LR
  D[Fuente versionada] --> X[Extraer, deduplicar y segmentar]
  X --> V[Índice por generación]
  A[Identidad y permisos] --> R[Recuperar dentro del ámbito]
  V --> R
  R --> F[Reordenar y revalidar acceso]
  F -->|Evidencia suficiente| M[Modelo y citas]
  F -->|Vacío| B[Abstenerse]
  M --> C[Comprobar ID, versión, permiso y respaldo]
  C -->|Revocado| B
```

Para políticas simples, [Knowledge Bases](../aws/knowledgebase/knowledgebase.go) concentra recuperación, generación y citas. Si se requiere inspección previa al envío, elegir Retrieve y construir el contexto localmente. Contrastar chunking fijo con solapamiento frente a semántico por recall y coste. Comparar reescritura, búsqueda híbrida y reranking controlando ACL y preservando IDs. Revertir recuperador e índice como par. Extraer un puerto común solo si más consumidores comparten forma de cita y reglas de acceso independientes del corpus.

**Revocación durante trabajo.** Avanzar versión de permisos y tombstone de fuente, bloquear admisión y cancelar trabajo cooperativo, impedir servir respuestas de una generación revocada y purgar históricos, fragmentos, vectores, resúmenes, prompts guardados y evaluaciones derivados. Condicionar escrituras tardías a generación vigente. Reautorizar antes de cada divulgación y al leer caché. Una revocación posterior al envío no recupera bytes ya transmitidos. Si el contrato exige control antes de liberar texto, retener la respuesta hasta validación y renunciar a entrega progresiva en esa ruta.

### G5

**Componer ejecución autorizada.** [ValidateToolCalls](../llm/turn.go) controla nombre conocido, IDs únicos por respuesta, objeto, esquema y validador. Limita a 64 llamadas y argumentos a 64 KiB por objeto. La compilación por llamada es candidata a reutilización acotada si un benchmark justifica memoria e invalidación por versión. Preferir esquema explícito y helper genérico opcional `Define[In,Out](name, schema, handler)` sobre registro reflectivo global. Registrar por proceso del consumidor, congelar contratos por turno y ejecutar en paralelo solo acciones independientes con admisión acotada.

```mermaid
sequenceDiagram
  participant M as Modelo
  participant A as Aplicación
  participant J as Registro durable
  participant T as Herramienta
  M->>A: Solicitud completa
  A->>A: Validar argumentos, autorizar y confirmar
  A->>J: Reservar acción y huella
  A->>T: Ejecutar con identidad estable
  alt Efecto confirmado
    T-->>A: Resultado
    A->>J: Persistir resultado y evento
    A->>M: Devolver resultado correlacionado
  else Caída o respuesta perdida
    A->>J: Recuperar intención pendiente
    A->>T: Consultar si es posible
    A->>J: Conciliar o escalar
  end
```

La clave de negocio distingue tenant, actor, operación, herramienta y versión. Vincular aprobación a datos exactos validados, ámbito y vigencia. Un ID de turno puede cambiar en una regeneración. Reservar en transacción y rechazar reutilización con contenido distinto. Usar [atomic](../database/atomic), [inbox](../inbox), [outbox](../outbox) dentro de la misma transacción compatible o [durable](../aws/durable) con DynamoDB. Una operación externa queda fuera de este commit.

| Garantía del destino | Recuperación tras caída |
|---|---|
| Idempotencia y consulta | Consultar primero. Repetir con misma clave solo bajo contrato y vigencia |
| Solo idempotencia | Repetir misma acción si la deduplicación continúa garantizada y se conserva la aprobación |
| Solo consulta | Esperar evidencia definitiva. Ausencia eventual no prueba que la orden no se ejecutó |
| Ninguna | Bloquear nuevo efecto y escalar. Un ledger local no acredita exactamente una ejecución externa |

Un agente limitado conserva sesión, turno, acciones, presupuesto y deadline. Cada paso verifica autorización, reserva recursos y detecta repetición de acción. Pausar para aprobación durable, revalidar al reanudar y finalizar ante límite o cancelación. [Agents](../aws/bedrockagent/agent.go) ya ofrece retorno de control. Para temporizadores largos, delegación y replay entre procesos evaluar [Step Functions](../aws/stepfunctions) o runtime externo. Desactivar el ejecutor manteniendo conciliación de pendientes. Solo extraer helpers si se repite la misma mecánica.

### G6

**Separar operación lógica, intento del wrapper, envío de inferencia y entrega de cola.** [aws/core.Load](../aws/core/core.go) instala aws.NopRetryer. El SDK base v1.49.1 define tres intentos estándar, pero la sesión observada usa uno por invocación SDK. Un transporte personalizado, un cliente construido fuera de esa ruta o un proxy pueden cambiar el número de envíos. [Retry del SDK](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-retries-timeouts.html) · [Dependencias](../aws/core/go.mod)

Con D entregas totales, F destinos intentados, W intentos del wrapper, S intentos del SDK y N elementos por intento, la cota condicional es D×F×W×S×N si cada elemento usa una operación, todas las capas agotan su máximo y no hay más bucles. 5×2×3×3 da 90 y con diez elementos 900. Con core.Load y los demás supuestos iguales da 30 y 300. El lote OpenAI nativo cuenta una petición por lote. Un último fallo en cada serie Titan permite alcanzar N. Fallos tempranos, deadline y breaker reducen el total. Una corrección semántica adicional se cuenta separadamente. Cinco entregas incluyen la inicial. No se midieron esos máximos.

[retry.WithRetryAfter](../retry/retry.go) expresa una espera mínima. Traducir ThrottleError cuando exista y verificar si queda tiempo. Conservar un único responsable del retry por ruta. [resilience](../resilience/resilience_test.go) prueba liberación de permiso durante la espera y exclusión de ambiguos. 429 o 503 requieren evidencia de repetibilidad. Un timeout remoto puede incurrir en gasto incluso sin texto recibido. Un breaker abierto permite otro destino elegible antes de envío. Una denegación o filtro obligatorio indisponible cierra toda la operación.

[Limiter.Acquire](../concurrency/limiter.go) ya limita peso simultáneo con liberación. [Wait(ctx,n)](../ratelimit/ratelimit.go) y [Allow(ctx,key,cost)](../ratelimit/redis/limiter.go) ya admiten coste. La admisión de solicitudes por intervalo difiere de reservar y conciliar tokens simultáneamente en varias dimensiones. Para fan-out, reservar atómicamente la suma admisible por usuario, destino y periodo, dar sublímites a las ramas, cancelar perdedoras y conciliar cada intento una vez por ID. Conservar desconocido tras pérdida de respuesta y liberar saldos demostrables. Evitar reponer cuota consumida como si fuese un permiso de concurrencia. Reconsiderar una API general de reservas si pagos y procesamiento de archivos requieren la misma atomicidad.

**Traza propuesta.** Operación lógica → A1 429 → espera → A2 503 recuperable → B1 respuesta válida. Cada intento tiene un span, una medición de envío y registro de uso cuando exista. El padre resume sin duplicar la suma. Contabilizar entrada, salida y caché conforme al proveedor y tarifa externa por fecha, región, unidad y modelo. Presupuesto diario/mensual y alarmas pertenecen al consumidor. La ausencia de Usage queda desconocida. Mantener aparte estimaciones y cargos confirmados.

[llm/otel](../llm/otel/otel.go) usa semconv/v1.41.0, histograma de duración y atributos de uso. StreamTurn mide el primer fragmento con texto, nombre o argumentos, que puede preceder al primer token visible. El decorador estructurado termina antes de la validación local del helper y puede registrar éxito de transporte ante un rechazo posterior del esquema. Añadir span lógico exterior y verificar ambos resultados. Mantener `error.type` y convenciones generales según su estabilidad, fijar las [convenciones GenAI](https://github.com/open-telemetry/semantic-conventions-genai) por instrumento y tratar los campos en desarrollo como sujetos a cambios. Marcar campos propios de costo o generación bajo namespace de aplicación. Usar dimensiones acotadas. Excluir prompts, respuestas, IDs personales, argumentos, secretos y causas crudas. Captura excepcional con autorización, minimización, almacenamiento separado y expiración. Revertir decoradores preservando auditoría obligatoria.

### G7

**Delegar MCP al SDK oficial.** La [especificación consultada](https://modelcontextprotocol.io/specification/2026-07-28) y el [SDK Go](https://github.com/modelcontextprotocol/go-sdk) requieren comprobar la revisión negociada y las funciones soportadas por la versión seleccionada. Evitar presuponer sesiones obligatorias para todas las revisiones. Para STDIO acotar ejecutable, entorno y ciclo de proceso. Para Streamable HTTP validar destino, identidad, origen aplicable y autorización por recurso. Mantener separados descubrimiento, permisos y ejecución. Listar herramientas, prompts y recursos paginados con límites. Verificar esquema y autorización en servidor en cada llamada. Cancelar y acotar respuestas. Registrar operación y estado, sin contenido.

Tras reconexión, renovar contexto de protocolo, recalcular herramientas y permisos por principal y servidor, invalidar definiciones modificadas y aprobaciones anteriores, tratar sesión expirada según versión. Probar alta, baja, cambio de esquema y revocación con cliente y servidor locales. Un ejemplo puede traducir schemas compatibles a Tool y devolver resultados validados. Eliminar el puente no afecta llm. Publicarlo fuera del núcleo solo ante demanda compartida y pruebas de negociación que justifiquen mantener la dependencia.

### G8

**Harness independiente.** Comparar pares A/B sobre el mismo corpus reservado, con versiones de datos, prompt, esquema, modelo solicitado y efectivo conocido, región, fecha, estrategia, parámetros, repeticiones y rúbrica. Separar desarrollo, validación y evaluación reservada. Medir dispersión por caso y diferencias pareadas con intervalos por remuestreo. Una temperatura cero no asegura identidad de resultados. Jueces automáticos con orden aleatorio y revisión humana ciega de discrepancias, errores sensibles y una muestra de acuerdos. Registrar versión del juez. Justificar umbral con exposición y coste de falsos positivos y negativos. Revertir modelo o prompt a combinación calificada. Un módulo solo aporta valor si varios conjuntos comparten ejecutor e informe.

## Trazabilidad

Cada fila conserva un único identificador de la matriz original. La acción propuesta se prueba con doble local salvo integraciones identificadas en [Verificación](#verificación). La columna final indica el resultado exigido y la incertidumbre. Los enlaces anclan la evidencia histórica a los mismos archivos de este HEAD.

| ID | Estado | Requisito | Evidencia | M | G | Decisión y responsable | Aceptación y brecha |
|---|---|---|---|---|---|---|---|
| 3.1a | Implementado | Chat con roles, opciones y contexto. | `ChatProvider` y `TurnProvider`. Una función `Ask` es opcional si elimina código repetido sin ampliar el puerto. [Chat](../llm/chat.go) · [Turnos](../llm/turn.go) | M2 M5 | G1 | Adaptador o biblioteca · Conservar | Con un fixture, enviar sistema y varios turnos. Conservar roles y orden. ¿Cuántos consumidores requieren una función abreviada? |
| 3.1b | Parcialmente implementado | JSON tipado, esquema, validación y metadatos. | `ConverseJSONWithUsage` ya cumple la función de generación tipada. Ampliar estrategias y paridad de errores preservando la API actual. [Structured](../llm/structured.go) · [Bedrock](../aws/bedrock/bedrock.go) | M2 M5 | G1 | Adaptador o biblioteca · Calificar | Inyectar truncamiento, JSON inválido, rechazo y fallo semántico. Cada error debe distinguirse y el resultado debe rechazarse. ¿Qué proveedores informan el motivo de forma fiable? |
| 3.1c | Parcialmente implementado | Cancelación, escape nativo y operaciones asíncronas. | Bedrock expone `Raw()`. Los trabajos remotos de inferencia requieren un contrato separado de los goroutines locales. [Bedrock](../aws/bedrock/bedrock.go) · [OpenAI](../llm/openai/openai.go) | M3 M4 | G2 | Adaptador o biblioteca · Separar trabajos | Cancelar una llamada o stream. Si existe un trabajo remoto, distinguir cancelar la espera de cancelar el trabajo. ¿Quién necesita inferencia batch persistente? |
| 3.2a | Disponible mediante composición | Plantillas y prompts versionados. | Componer structs, `embed.FS`, `text/template` y roles. Validar datos antes de renderizar. [Mensajes](../llm/chat.go) | M2 | G1 | Aplicación · Componer | Probar datos válidos, omitidos y texto con apariencia de instrucción. Los omitidos no llegan al modelo y el texto conserva su rol de usuario. ¿Quién aprueba cada versión? |
| 3.2b | Ausente | Prompt Management y estimación portable. | Integrar Prompt Management en un adaptador AWS si hay demanda. Selección de ejemplos, contexto y estimación dependen del consumidor. [Converse y Prompt Management](https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html) | M1 M5 | G2 | Adaptador o biblioteca · Delegar AWS | Comparar prompt local y administrado. Configurar un campo incompatible y observar un error explícito. ¿Basta el SDK nativo? |
| 3.3a | Parcialmente implementado | Orden y errores parciales en lotes. | OpenAI compatible envía un lote. Bedrock adapta una invocación por elemento. El puerto conserva orden y uso opcional, sin resultados parciales indexados. [Puerto](../llm/embed.go) · [OpenAI](../llm/openai/embed.go) · [Bedrock](../llm/bedrock/embed.go) | M5 M6 | G3 | Adaptador o biblioteca · Extensión opcional | Fallar en el segundo de tres elementos. Una extensión parcial debe correlacionar índices y reenviar solo los fallidos. ¿Justifica el caso un puerto adicional? |
| 3.3b | Parcialmente implementado | Compatibilidad de vectores. | Validación de dimensión existente. Identificar espacio por modelo, revisión, dimensión y preprocesamiento. La normalización y la multimodalidad requieren contratos verificables. [Validación](../vector/vector.go) | M1 M2 | G3 | Adaptador o biblioteca · Versionar espacio | Probar dos modelos de igual dimensión. Separar índices, reindexar y revertir el puntero de lectura. ¿Qué identidad estable publica el proveedor? |
| 3.4a | Implementado | Upsert, coseno, filtro de igualdad y borrado. | Conservar `vector.Store`. Lotes, índices, paginación administrativa, híbrido y otras distancias pueden ser extensiones o API nativa. [Puerto](../vector/vector.go) · [pgvector](../vector/pgvector/pgvector.go) · [S3 Vectors](../vector/s3/s3.go) | — | G3 | Adaptador o biblioteca · Conservar | Suite común para upsert, orden fuera de empates, tolerancia de distancia y borrado repetido. ¿Qué extensiones tienen demanda común? |
| 3.4b | Parcialmente implementado | Filtros y ámbito de tenant. | pgvector filtra en SQL. El consumidor establece identidad y ámbito confiables en todos los accesos. Medir el recall con índices aproximados y filtros selectivos. [SQL](../vector/pgvector/pgvector.go) · [pgvector](https://github.com/pgvector/pgvector) · [RLS](https://www.postgresql.org/docs/current/ddl-rowsecurity.html) | — | G4 | Aplicación · Acotar acceso | Indexar documentos similares de A y B. La búsqueda de A solo devuelve A y un borrado de A conserva B. ¿Separación física, RLS o ámbito obligatorio por adaptador? |
| 3.5a | Disponible mediante composición | Recuperación administrada o propia. | Knowledge Bases aporta fragmentos y citas; el ejemplo compone embeddings y búsqueda. El corpus determina chunking, deduplicación, híbrido y reordenamiento. [Knowledge Bases](../aws/knowledgebase/knowledgebase.go) · [RAG](../examples/rag) | — | G4 | Aplicación · Componer | Medir recall@k con corpus etiquetado y una línea base exacta. ¿Quién mantiene relevancia y permisos? |
| 3.5b | Parcialmente implementado | Citas, evidencia y revocación. | Las citas estructuradas son una base. La pertenencia de una cita a la lista no verifica el respaldo de la afirmación. [Citas administradas](../aws/knowledgebase/knowledgebase.go) | — | G4 | Aplicación · Verificar citas | Probar consulta respondible, sin evidencia y con fuente revocada. Exigir cita autorizada, abstención o fallo según política. ¿Qué respaldo resulta suficiente para el producto? |
| 3.6a | Implementado | Invocación del agente administrado y retorno de control. | El adaptador permite sesión, acción y resultado correlacionados. AgentCore tiene un borde propio de ciclo de vida. [Agente](../aws/bedrockagent/agent.go) · [Prueba](../aws/bedrockagent/agent_test.go) · [AgentCore](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/harness-models.html) | — | G5 | Adaptador o biblioteca · Conservar | Reanudar con el identificador correcto y rechazar el incorrecto. ¿Se necesita Runtime, Memory o un agente ya desplegado? |
| 3.6b | Disponible mediante composición | Agentes propios, duración y presupuestos. | Componer turnos, persistencia, inbox y outbox. La planificación, objetivos y delegación pertenecen a la aplicación o un runtime externo. [Turnos](../llm/turn.go) · [ADR SQL y entrega](../docs/adr/0004-sql-transactions-and-delivery.md) | M4 M6 | G5 | Aplicación · Componer | Interrumpir tras el efecto antes de persistir y agotar el presupuesto. Conciliar el efecto y detener nuevas acciones. ¿Qué herramientas permiten consultar su resultado? |
| 3.7a | Implementado | Solicitud de herramienta tipada y correlación. | `Tool`, `ToolCall`, `TurnRequest` y `ValidateToolCalls` cubren el contrato base. [Turnos](../llm/turn.go) | M2 M5 | G5 | Adaptador o biblioteca · Conservar | Probar dos llamadas, argumentos fragmentados y esquema inválido. Entregar solo solicitudes con argumentos completos y válidos. ¿Conviene compilar el esquema al registrar? |
| 3.7b | Disponible mediante composición | Ejecución, aprobación y deduplicación. | La aplicación autoriza y asocia la aprobación a identidad, versión, acción y argumentos exactos. Reutilizar límites, plazos y primitivas de persistencia. | M6 | G5 | Aplicación · Conciliar | Repetir un ID con argumentos iguales y diferentes. Reutilizar el resultado en el primer caso, rechazar el conflicto en el segundo. ¿El destino ofrece idempotencia propia? |
| 3.8 | Ausente | MCP. | SDK oficial de Go para cliente/servidor. Un puente opcional puede integrar herramientas fuera de `llm`. STDIO requiere control del proceso y su entorno. Streamable HTTP requiere autenticación, validación, sesiones y negociación. [SDK Go](https://github.com/modelcontextprotocol/go-sdk) · [Especificación](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/transports/streamable-http.mdx) | — | G7 | Adaptador o biblioteca · Delegar SDK | Reconectar con permisos revocados o esquemas cambiados. Renegociar y desautorizar llamadas obsoletas. ¿Se requiere cliente, servidor o ambos? |
| 3.9 | Disponible mediante composición | Historial y memoria. | Componer PostgreSQL/DynamoDB para historial versionado, Redis o memoria local para estado efímero y vectores para recuperación derivada. Mantener retención, resúmenes y borrado coordinado en la aplicación. [Turnos](../llm/turn.go) | M4 | G5 | Aplicación · Coordinar borrado | Escribir concurrentemente y borrar con un indexador en curso. Comprobar consistencia, aislamiento y ausencia de resurrección. ¿Qué plazo toleran índices y backups? |
| 3.10 | Disponible mediante composición | Enrutamiento, fan-out, fan-in y flujos. | Componer `concurrency`, `resilience` y `engine.Stack`. Un grafo durable introduce semántica propia de checkpoints y replay. [Concurrency](../concurrency) · [Resilience](../resilience) · [Engine](../engine) | M4 M6 | G6 | Aplicación · Acotar ramas | Ejecutar ramas lenta, fallida y útil con reserva compartida. Cancelar perdedoras y conciliar uso. ¿El fan-out compensa su costo frente a fallback secuencial? |
| 3.11 | Parcialmente implementado | Guardrails, filtrado y validación. | AWS representa decisión y hallazgos. Una interfaz pequeña puede evaluar entrada y salida. IAM, residencia, PII, autorización y fail-closed necesitan política explícita. [Guardrails](../aws/guardrails/guardrails.go) · [Pruebas](../aws/guardrails/guardrails_test.go) | M3 M6 | G6 | Adaptador o biblioteca · Evaluar política | Indisponer un control obligatorio. Bloquear solicitud y fallback que lo omita, y comprobar ausencia de contenido sensible. ¿Qué controles admiten degradación? |
| 3.12a | Parcialmente implementado | Entradas multimodales. | `Part` y mapeos por proveedor. Verificar MIME, tamaño y referencias con permisos antes de inferir. Evitar materialización ilimitada. [Part](../llm/turn.go) · [Bedrock](../llm/bedrock/turn.go) · [OpenAI](../llm/openai/turn.go) | M2 M3 M5 | G1 | Adaptador o biblioteca · Validar entradas | Enviar PDF con MIME discordante, objeto sobredimensionado y referencia sin permiso. Rechazar temprano y cerrar el cuerpo. ¿Qué resolutores de archivos se requieren? |
| 3.12b | Disponible mediante composición | Extracción y transcripción especializadas. | Textract tiene flujo asíncrono paginado y Transcribe es un módulo independiente. TTS, audio generativo, video e imagen de salida ameritan puertos propios si aparece semántica común. [Textract](../aws/textract/async.go) · [Transcribe](../aws/transcribe) | M5 | G1 | Adaptador o biblioteca · Especializar | Extraer PDF multipágina, comprobar procedencia y cancelar solo la espera. ¿Qué formatos justifican una suite portable? |
| 3.13 | Parcialmente implementado | Streaming y liberación. | Callbacks, fragmentos de herramientas y resumen final. Completar paridad de cancelación, buffers, desconexión y salida parcial. SSE y WebSocket pertenecen al adaptador de entrada. [Bedrock](../llm/bedrock/turn.go) · [Pruebas OpenAI](../llm/openai/turn_test.go) | M4 M6 | G1 | Adaptador o biblioteca · Conservar callback | Recibir el primer fragmento antes del fin, ralentizar y cancelar el consumidor. Observar cierre, estado parcial y cero duplicados o goroutines retenidas. ¿Hace falta un iterador adicional? |
| 3.14 | Ausente | Harness general de evaluación. | `llmtest` prueba contrato. Un harness opcional registraría dataset, rúbrica, versión y repeticiones. Los criterios de calidad pertenecen al producto. [Fakes](../llm/llmtest) | — | G8 | Aplicación · Harness | Comparar dos versiones sobre conjunto reservado, repeticiones y juicio humano/automático. Reportar variabilidad y desacuerdos. ¿Qué umbral tiene sentido por caso de uso? |
| 3.15 | Parcialmente implementado | Uso, costo y presupuesto. | El uso puede estar ausente. Tarifas externas versionadas y reservas atómicas distribuidas permiten separar estimado, reservado, confirmado y desconocido. [Usage](../llm/chat.go) | M6 | G6 | Aplicación · Reservar | Enviar llamadas concurrentes cerca del límite y una sin uso informado. Verificar admisión, conciliación y ausencia de un cero inventado. ¿Se exige admisión estimada o control de gasto confirmado? |
| 3.16 | Disponible mediante composición | Caché exacta. | Reutilizar `GetOrLoad`. El consumidor fija tenant, permisos, modelo, prompt, esquema, datos y TTL. Caché semántica y caché nativa del prompt requieren garantías separadas. [Cache](../cache/cache.go) | M1 M4 | G4 | Aplicación · Invalidar | Cambiar cada componente manteniendo la consulta. Comprobar aislamiento e invalidación de derivados. ¿Qué datos pueden conservarse? |
| 3.17 | Parcialmente implementado | Observabilidad GenAI. | Decoradores para estructurado, turnos y embeddings. Completar cobertura de chat, separación lógico/físico, tiempo al primer fragmento, cardinalidad y revisión de convenciones. [Decorador](../llm/otel/otel.go) · [Omisión de contenido](../llm/otel/otel_test.go) · [Convenciones GenAI](https://github.com/open-telemetry/semantic-conventions-genai) | M6 | G6 | Adaptador o biblioteca · Decorar | Reconstruir retry y fallback mediante una traza, sin conteo doble ni prompts o argumentos. ¿Qué revisión de convenciones se fija? |
| 3.18 | Disponible mediante composición | Retry, breaker, bulkhead, cuotas y cancelación. | `retry.WithRetryAfter` complementa una política autorizada. `resilience` prueba presupuesto, liberación de permiso y exclusión de errores ambiguos. Documentar coordinación con el SDK y límites de tokens. [Retry](../retry/retry.go) · [Pruebas](../resilience/resilience_test.go) | M6 | G6 | Adaptador o biblioteca · Componer | Inyectar 429, 503, timeout ambiguo y cancelación. Contar llamadas físicas, permiso ocupado y tiempo. ¿Qué capa ejecuta el retry por cliente? |
| 3.19 | Parcialmente implementado | Proveedores y compatibilidad. | Bedrock y OpenAI compatible cubren el contrato observado. Calificar cada destino y operación antes de prometer portabilidad. [Bedrock](../llm/bedrock) · [OpenAI](../llm/openai) | M1 M5 | G2 | Adaptador o biblioteca · Calificar | Dos adaptadores completos y uno limitado pasan la misma suite aplicable y rechazan requisitos ausentes. ¿Qué divergencia amerita cliente propio? |
| 3.20 | Parcialmente implementado | DX, inyección y YAML. | Provider de instancias AWS, configuración explícita e inyección directa. Conviene documentar un ensamblaje equivalente y su precedencia. [Provider](../engine/providers/aws/bedrock/provider.go) · [Configuración](../docs/adr/0003-explicit-configuration.md) | M2 M3 | G2 | Adaptador o biblioteca · Documentar | Probar valores equivalentes, omitidos, cero y conflictos. Obtener el mismo request y diagnósticos sin secretos. ¿Se requiere recarga o basta redeploy? |
| 3.21 | Requiere validación | Cambio de identificador al construir; compatibilidad real pendiente. | Ver recorrido, matriz por operación y M1–M6. | M1 M2 M3 M4 M5 M6 | G2 | Adaptador o biblioteca · Resolver opcionalmente | Ejecutar el mismo binario con A/B por YAML y DI. Conservar contratos y medir calidad por separado. |

**Cobertura de 30 filas en 21 secciones.** 4 implementadas, 13 parciales, 9 disponibles mediante composición, 3 ausentes y 1 por validar. M y G son referencias cruzadas y no suman casos. 3.21 registra la incertidumbre de A/B real. La sustitución al construir sí existe.

## Inventario

Inspección de [modules.tsv](../modules.tsv), go.mod y declaraciones Go. La tabla muestra versión declarada, presencia de tag local exacto, símbolo público de entrada o contrato, número de tests TestXxx detectados en la raíz y dependencias declaradas en go.mod (directas + indirectas). El tag local no verifica instalación desde el proxy. Abrir cada directorio para consultar sus contratos y pruebas. Los conteos excluyen subpaquetes, ejemplos y fuzz. Se trata de inventario estático, no cobertura de ejecución.

| Módulo | Versión / tag local | Símbolos representativos | Tests | Dependencias | Uso y límite de composición |
|---|---|---|---|---|---|
| [llm](../llm) | v0.2.2 / sí | ConverseJSONWithUsage, ConverseJSON, Converse, ValidateToolCalls | 2 | [1 + 3](../llm/go.mod) | Contratos, transporte o ensamblaje G1/G2/G6. Capacidades por modelo pendientes |
| [llm/bedrock](../llm/bedrock) | v0.2.3 / sí | New, Chat, Embed, Converse | 6 | [7 + 16](../llm/bedrock/go.mod) | Contratos, transporte o ensamblaje G1/G2/G6. Capacidades por modelo pendientes |
| [llm/openai](../llm/openai) | v0.2.2 / sí | New, Chat, Embed, Stream | 12 | [1 + 4](../llm/openai/go.mod) | Contratos, transporte o ensamblaje G1/G2/G6. Capacidades por modelo pendientes |
| [llm/otel](../llm/otel) | v0.1.2 / sí | New, Structured, Turns, Embeddings | 1 | [4 + 5](../llm/otel/go.mod) | Contratos, transporte o ensamblaje G1/G2/G6. Capacidades por modelo pendientes |
| [engine/providers/aws/bedrock](../engine/providers/aws/bedrock) | v0.1.3 / sí | Open, DefaultConfig | 1 | [4 + 17](../engine/providers/aws/bedrock/go.mod) | Contratos, transporte o ensamblaje G1/G2/G6. Capacidades por modelo pendientes |
| [aws/bedrock](../aws/bedrock) | v0.2.3 / sí | ConverseJSON, New, Embed, DefaultConfig | 4 | [3 + 14](../aws/bedrock/go.mod) | Servicios administrados G1/G4/G5. IAM y comportamiento real pendientes |
| [aws/bedrockagent](../aws/bedrockagent) | v0.1.3 / sí | New, DefaultConfig, Raw, Invoke | 1 | [3 + 14](../aws/bedrockagent/go.mod) | Servicios administrados G1/G4/G5. IAM y comportamiento real pendientes |
| [aws/knowledgebase](../aws/knowledgebase) | v0.1.3 / sí | New, DefaultConfig, Raw, Retrieve | 1 | [3 + 14](../aws/knowledgebase/go.mod) | Servicios administrados G1/G4/G5. IAM y comportamiento real pendientes |
| [aws/guardrails](../aws/guardrails) | v0.1.3 / sí | New, DefaultConfig, Raw, Evaluate | 1 | [3 + 14](../aws/guardrails/go.mod) | Servicios administrados G1/G4/G5. IAM y comportamiento real pendientes |
| [aws/textract](../aws/textract) | v0.2.3 / sí | New, StartExpenseAnalysis, GetExpenseAnalysis, DefaultPollOptions | 2 | [4 + 12](../aws/textract/go.mod) | Extracción, texto, visión, audio o endpoint. Semántica especializada, verificar formatos reales |
| [aws/comprehend](../aws/comprehend) | v0.2.3 / sí | New, DefaultConfig, Raw, DetectSentiment | 2 | [3 + 13](../aws/comprehend/go.mod) | Extracción, texto, visión, audio o endpoint. Semántica especializada, verificar formatos reales |
| [aws/rekognition](../aws/rekognition) | v0.2.3 / sí | New, DetectModerationLabels, DefaultConfig, Raw | 2 | [3 + 13](../aws/rekognition/go.mod) | Extracción, texto, visión, audio o endpoint. Semántica especializada, verificar formatos reales |
| [aws/transcribe](../aws/transcribe) | v0.2.3 / sí | New, Start, DefaultWaitOptions, Wait | 2 | [4 + 12](../aws/transcribe/go.mod) | Extracción, texto, visión, audio o endpoint. Semántica especializada, verificar formatos reales |
| [aws/sagemaker](../aws/sagemaker) | v0.2.3 / sí | New, DefaultConfig, Raw, InvokeJSON | 2 | [3 + 14](../aws/sagemaker/go.mod) | Extracción, texto, visión, audio o endpoint. Semántica especializada, verificar formatos reales |
| [vector](../vector) | v0.1.0 / sí | ValidateKey, ValidateVector, ValidateMetadata | 0 | [0 + 0](../vector/go.mod) | Índice y búsqueda G3/G4. Consistencia, aislamiento y distancia por backend |
| [vector/pgvector](../vector/pgvector) | v0.1.0 / sí | New, DefaultConfig, Put, Query | 0 | [1 + 0](../vector/pgvector/go.mod) | Índice y búsqueda G3/G4. Consistencia, aislamiento y distancia por backend |
| [vector/s3](../vector/s3) | v0.1.3 / sí | NewCosine, Put, Query, Delete | 0 | [2 + 16](../vector/s3/go.mod) | Índice y búsqueda G3/G4. Consistencia, aislamiento y distancia por backend |
| [aws/s3vectors](../aws/s3vectors) | v0.2.3 / sí | New, DefaultConfig, Dimension, Raw | 1 | [4 + 12](../aws/s3vectors/go.mod) | Índice y búsqueda G3/G4. Consistencia, aislamiento y distancia por backend |
| [aws/opensearch](../aws/opensearch) | v0.1.3 / sí | New, DefaultConfig, Index, Search | 1 | [2 + 13](../aws/opensearch/go.mod) | Índice y búsqueda G3/G4. Consistencia, aislamiento y distancia por backend |
| [config](../config) | v0.1.0 / sí | New, Load, Decode, DefaultConfig | 26 | [1 + 0](../config/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [config/yaml](../config/yaml) | v0.1.0 / sí | New, Load, DefaultConfig | 16 | [2 + 1](../config/yaml/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [config/viper](../config/viper) | v0.1.2 / sí | New, DefaultConfig | 8 | [2 + 16](../config/viper/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [engine](../engine) | v0.1.0 / sí | Load, DefaultConfig, InstanceNames, DecodeInstance | 4 | [1 + 1](../engine/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [presets/aws](../presets/aws) | v0.1.3 / sí | Load, Middleware, DefaultRetryConfig, RetryReads | 2 | [4 + 15](../presets/aws/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [presets/full](../presets/full) | v0.1.3 / sí | Open, DefaultConfig | 1 | [15 + 38](../presets/full/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [aws/core](../aws/core) | v0.1.3 / sí | Load, Call, CallRead, IsRetryableRead | 2 | [3 + 11](../aws/core/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [aws/parameterstore](../aws/parameterstore) | v0.1.0 / sí | New, DefaultConfig, Decorate | 3 | [1 + 1](../aws/parameterstore/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [aws/appconfig](../aws/appconfig) | v0.1.3 / sí | Open, DefaultConfig, Raw, Current | 2 | [3 + 13](../aws/appconfig/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [aws/secrets](../aws/secrets) | v0.1.3 / sí | New, DefaultConfig, Raw, Get | 2 | [3 + 13](../aws/secrets/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [aws/secretsmanager](../aws/secretsmanager) | v0.2.1 / sí | New, CreateImmutable, DefaultConfig, Raw | 3 | [3 + 13](../aws/secretsmanager/go.mod) | Fuentes, sesión o ciclo de vida M3/M4. Integrar solo fuentes necesarias y probar rotación |
| [client](../client) | v0.1.0 / sí | Chain, Do | 14 | [0 + 0](../client/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [client/otel](../client/otel) | v0.1.1 / sí | New, DefaultConfig | 13 | [4 + 1](../client/otel/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [retry](../retry) | v0.2.0 / sí | WithRetryAfter, DefaultConfig, Do | 15 | [0 + 0](../retry/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [resilience](../resilience) | v0.2.1 / sí | Wrap, DefaultConfig | 12 | [2 + 0](../resilience/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [circuitbreaker](../circuitbreaker) | v0.1.0 / sí | New, DefaultConfig, Execute, Run | 18 | [0 + 0](../circuitbreaker/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [concurrency](../concurrency) | v0.1.0 / sí | Batch, Map, From, FanIn | 41 | [0 + 0](../concurrency/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [ratelimit](../ratelimit) | v0.1.0 / sí | New, Allow, Wait | 14 | [0 + 0](../ratelimit/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [ratelimit/redis](../ratelimit/redis) | v0.1.2 / sí | New, DefaultConfig, Allow | 2 | [1 + 6](../ratelimit/redis/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [cache](../cache) | v0.1.0 / sí | New, DefaultConfig, GetOrLoad | 1 | [1 + 0](../cache/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [httpclient](../httpclient) | v0.1.0 / sí | New, NewRequest, Do, HTTPClient | 36 | [0 + 0](../httpclient/go.mod) | Composición G6. Presupuesto global y política de repetición externos |
| [database/atomic](../database/atomic) | v0.1.0 / sí | Open, DefaultConfig, Borrow, DB | 11 | [0 + 0](../database/atomic/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [database/postgres](../database/postgres) | v0.1.2 / sí | Open, DefaultConfig, Connector | 3 | [2 + 12](../database/postgres/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [database/redis/native](../database/redis/native) | v0.1.2 / sí | Open, DefaultConfig, Native, Ping | 6 | [1 + 6](../database/redis/native/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/storage](../aws/storage) | v0.5.1 / sí | New, Open, PutIfAbsent, Head | 11 | [3 + 16](../aws/storage/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/table](../aws/table) | v0.3.3 / sí | New, Transact, TransactionConditional, QueryPage | 3 | [4 + 15](../aws/table/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/durable](../aws/durable) | v0.2.3 / sí | New, Stage, DispatchPage, ApplyOnce | 3 | [2 + 19](../aws/durable/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/queue](../aws/queue) | v0.2.3 / sí | New, SendBatch, DefaultConsumeOptions, Consume | 12 | [4 + 12](../aws/queue/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/lambdaevents](../aws/lambdaevents) | v0.1.3 / sí | HTTP, HTTPWithConfig, HTTPV1, DeduplicateWithInbox | 17 | [6 + 23](../aws/lambdaevents/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [aws/stepfunctions](../aws/stepfunctions) | v0.1.3 / sí | New, Start, DefaultConfig, Raw | 3 | [5 + 12](../aws/stepfunctions/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [messaging/kafka](../messaging/kafka) | v0.1.2 / sí | New, Subscribe, DefaultConfig, Publish | 6 | [1 + 9](../messaging/kafka/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [idempotency](../idempotency) | v0.1.0 / sí | DefaultConfig | 1 | [0 + 0](../idempotency/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [inbox](../inbox) | v0.1.0 / sí | DefaultConfig | 0 | [0 + 0](../inbox/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [outbox](../outbox) | v0.1.0 / sí | DefaultConfig, AppendJSON, Publish, Dispatch | 3 | [0 + 0](../outbox/go.mod) | Estado, entregas y efectos G5. Probar reentrega y límites transaccionales |
| [telemetry/otel](../telemetry/otel) | v0.1.2 / sí | New, Inject, Extract, InjectAMQP | 17 | [5 + 7](../telemetry/otel/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [logging](../logging) | v0.1.0 / sí | New, DefaultConfig | 29 | [0 + 0](../logging/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [validation](../validation) | v0.1.0 / sí | DefaultConfig | 1 | [0 + 0](../validation/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [health](../health) | v0.1.0 / sí | New, Ready, Check, DefaultConfig | 18 | [0 + 0](../health/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [router](../router) | v0.1.0 / sí | New, Wrap, Handle, Use | 20 | [0 + 0](../router/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [router/operations](../router/operations) | v0.1.0 / sí | New, DefaultConfig | 5 | [1 + 0](../router/operations/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [rpc/grpc](../rpc/grpc) | v0.1.2 / sí | ver paquete | 0 | [1 + 29](../rpc/grpc/go.mod) | Borde y observabilidad G6. Validar privacidad y propagación por transporte |
| [examples/rag](../examples/rag) | - / sin confirmar | ver paquete | 2 | [14 + 30](../examples/rag/go.mod) | Composición demostrativa. Integración real pendiente |
| [examples/document-ai](../examples/document-ai) | - / sin confirmar | ver paquete | 1 | [16 + 28](../examples/document-ai/go.mod) | Composición demostrativa. Integración real pendiente |
| [examples/assembled-app](../examples/assembled-app) | - / sin confirmar | ver paquete | 13 | [104 + 95](../examples/assembled-app/go.mod) | Composición demostrativa. Integración real pendiente |

[llmtest](../llm/llmtest) es un subpaquete de llm. engine/providers y presets agrupan módulos. La raíz del [workspace](../go.work) no es un consumidor. [Standalone](../examples/standalone), [harness](../harness) y [Makefile](../Makefile) separan consumo, integración y calificación. Las dependencias permitidas por el catálogo y el grafo efectivo compilado tienen propósitos distintos. llm arrastra jsonschema/v6 y dependencias indirectas incluso en su módulo básico. vector usa stdlib. llm/bedrock añade SDK, eventstream y Smithy, y llm/otel importa las APIs de OTel. Medir con go list -deps y compilación del consumidor antes de fragmentar el núcleo. No se verificó individualmente toda declaración de compatibilidad o de migración de los módulos auxiliares.

**Identificadores.** [TitanTextEmbeddingsV2](../aws/bedrock/embed.go) protege un formato específico. El [adaptador](../llm/bedrock/embed.go) vuelve a usar esa constante al informar el modelo. Si se amplía el codec, obtener el identificador del cliente efectivo. En [la prueba RAG](../examples/rag/main_test.go), qwen2.5:0.5b y all-minilm identifican modelos de evaluación local. El literal de 30 días en fixture es un dato sintético. Los defaults de tokens y dimensiones son límites de configuración. El hallazgo de acoplamiento está en el ensamblaje de dos operaciones del ejemplo, no se acreditó un inventario exhaustivo de literales de todos los consumidores.

## Comparaciones

### API y experiencia del desarrollador

```go
// SDK directo, fragmento ilustrativo con input ya construido.
nativeResult, err := native.Converse(ctx, &input)

// API actual para una llamada simple.
reply, err := chat.Chat(ctx, llm.ChatRequest{
    Messages: []llm.Message{{Role: llm.RoleUser, Text: question}},
})

// Hipótesis de helper libre, sin ampliar ChatProvider.
reply, err := Ask(ctx, chat, question)
```

Converse devuelve argumentos crudos en llm.Provider. ConverseStructured añade opciones y Summary. ConverseJSON y ConverseJSONWithUsage son helpers genéricos que materializan T. Chat y Stream operan sobre mensajes de texto. CompleteTurn y StreamTurn añaden herramientas y partes. Embed representa una lista, incluso para un elemento. Una tabla de elección en el README resuelve parte del descubrimiento sin añadir Generate como sinónimo. Ask solo elimina la construcción de un mensaje y debería conservar metadatos y errores.

**Proveedor externo.** Un tercero puede publicar su propio módulo con un cliente HTTP privado e importar solo llm. Para chat síncrono puro existe una limitación concreta. [ChatProvider](../llm/chat.go) también exige Stream y TurnProvider agrupa dos métodos. Un consumidor puede declarar la interfaz siguiente y aceptar tanto clientes actuales como uno privado. Esto evita métodos que siempre fallan. Si se repite la necesidad, un puerto adicional de un método simplifica la adopción. Los validadores de requests son públicos, compileSchema y enforceSchema son privados. Reutilizar el helper tipado o ValidateToolCalls según la operación.

```go
// Diseño ilustrativo de un consumidor independiente.
type Text interface {
    Chat(context.Context, llm.ChatRequest) (llm.ChatResponse, error)
}
type Private struct {
    Send func(context.Context, llm.ChatRequest) (llm.ChatResponse, error)
}
func (p Private) Chat(ctx context.Context, r llm.ChatRequest) (llm.ChatResponse, error) {
    if err := r.Validate(); err != nil { return llm.ChatResponse{}, err }
    return p.Send(ctx, r)
}
var _ Text = Private{}

// Prueba conceptual de contrato con factory local y captura del transporte.
func TestPrivate(t *testing.T) {
    checkText(t, newLocalPrivate)
}
```

La factory, Send y checkText son responsabilidad del ejemplo hipotético. Una integración estructurada puede implementar solo StructuredProvider. El especializado implementa Embedder y el almacén externo Store con Put/Query/Delete. Un proveedor de herramientas y streaming implementa TurnProvider. Probar cada capacidad con el mismo conjunto de peticiones válidas, inválidas, canceladas y respuestas límite. [llmtest.New](../llm/llmtest/provider.go) aporta dobles. Una suite CheckChat o CheckEmbeddings exportada sería nueva. Los decoradores actuales aceptan puertos concretos, la resiliencia se aplica mediante una operación tipada y el SDK privado queda en el adaptador.

| Escenario | SDK directo | go-engine actual | Alternativa y efecto estimado |
|---|---|---|---|
| Texto | Bloques y extracción manual | ChatRequest y Chat | Ask ahorra el literal, valor marginal |
| Historial | Mapear roles | Messages | Conservar |
| JSON | Esquema, stop y parseo | Request y helper tipado | M5 cambia el adaptador |
| Streaming | Eventos y Close | Callback y resumen | Conservar y probar parcialidad |
| Herramientas | Traducir eventos e IDs | Tool y TurnRequest | Define opcional elimina codecs repetidos |
| Embeddings | Construir lote o bucle | Embed | Resultados parciales si hay demanda |
| Modelo | ID y restricciones | Config y New | M1 añade diagnóstico |
| Proveedor | Cambiar SDK y mapeo | Sustituir ensamblaje | Suite común reduce incertidumbre |
| Fallback | Lógica propia | Wrap y selector del caso | Requisitos por candidato |
| Telemetría | Instrumentar cada operación | Decorator para tres puertos | Añadir chat si hay consumo |
| Tests sin red | Fixtures del transporte | llmtest | Suite por capacidad |
| YAML | Decodificación propia | Source, Load, Open | Receta única |
| Adaptador externo | Protocolo propio | Puerto pequeño salvo pares de métodos | Interfaz mínima del consumidor |

Medición estática del ejemplo de configuración previo, sin imports ni creación de sesión. Ruta por DI con dos constructores (AWS y adaptación). Ruta con motor con cuatro llamadas de ensamblaje (yaml.New, engine.Load, named.Open y br.New). El cambio A/B afecta una clave y cero líneas del caso compatible. Para medir esfuerzo real, comparar consumidores compilables con mismo manejo de fallos, contar líneas tras gofmt, imports, campos, interfaces, código de pruebas y dependencias con GOWORK=off. Un formato nuevo exige codec y fixtures aunque el caso de uso conserve cero cambios.

### Streaming y ciclo de vida

| Punto | Retry o fallback y costo | Señal y recursos |
|---|---|---|
| Antes de envío | Permitido si autorizado y queda plazo, sin inferencia enviada | Comprobar ctx y liberar reserva |
| Tras envío | Resultado incierto, gasto posible | Cancelar transporte y registrar intento |
| Cabeceras | Solo error clasificado repetible | Cerrar cuerpo y respetar Retry-After |
| Fragmento interno | Solo política explícita de duplicación de coste sin efecto visible | Descartar buffers al abortar |
| Primera entrega a yield | Umbral conservador de visibilidad, cesan reenvíos | Registrar parcial incluso si callback falla |
| Texto en curso | Continuación o cierre, gasto parcial posible | Propagar error del consumidor |
| Argumentos parciales | Nunca ejecutar delta | Acotar por ID, validar al final |
| Contenido completo | No repetir para recuperar uso | Esperar evento de parada acotado |
| Falta uso final | Uso desconocido, comprobar fin de protocolo | Conservar evidencia y causa |
| Cierre | Ningún reenvío por fallo de cierre | Liberar stream, permisos y referencias |

El callback serial aplica presión local y transmite error y resumen. Un iterador facilita range y break pero obliga a resolver dónde vive el resumen final. Un stream abierto habilita lectura manual y transfiere al consumidor el riesgo de olvidar Close. Mantener callback y probar lector bloqueado que coopera con ctx. Un callback arbitrario que nunca retorna no puede cancelarse de forma segura desde fuera. Medir buffers del SDK, desconexión SSE/HTTP o WebSocket y cierre temprano antes de agregar otra API.

### Costo de propiedad

Estimaciones cualitativas según cantidad de protocolos, estado compartido y servicios. Incertidumbre mayor en resolución automática, reconciliación y calidad por falta de mediciones reales.

| ID | Superficie y dependencias | Pruebas e infraestructura | Variación externa, riesgo y compatibilidad | Aprendizaje y beneficio |
|---|---|---|---|---|
| G1 | Pequeña, SDK ya usado | Fixtures y modelos opt-in | Media, semántica de errores. Preservar causas | Bajo, evita reintentos improcedentes |
| G2 | Resolver opcional, metadatos aislados | Perfiles, IAM y carreras | Alta, catálogo obsoleto. Opt-in | Medio-alto, diagnóstico previo |
| G3 | Dos puertos existentes, opcional parcial | Dos índices y fallos intermedios | Media, índices incompatibles | Medio, elimina cliente combinado |
| G4 | Ejemplo, almacenes actuales | ACL y corpus real | Alta por producto, riesgo de duplicar autorización | Medio, citas trazables |
| G5 | Helpers opcionales y registro del consumidor | Doble externo y caída | Alta, efecto incierto. Mantener versiones de acciones | Alto, recuperación verificable |
| G6 | Decoradores y límites existentes | Captura OTel y concurrencia | Media, duplicación de métricas | Medio, atribución por envío |
| G7 | SDK externo en integración separada | Transporte y revocación | Alta, cambios de especificación | Medio, interoperabilidad |
| G8 | Harness separado | Corpus, jueces y ejecución voluntaria | Alta, deriva estadística | Medio, comparación verificable |

**Compatibilidad transversal.** Evitar ampliar interfaces implementadas externamente. Añadir campos puede romper literales posicionales y la comparabilidad de structs. Variar defaults, errores unidos o límites altera comportamiento incluso si compila. Verificar consumidores antiguos, fallos y datos persistidos con lector viejo/nuevo. Mantener transporte nativo disponible, fixtures de esquema anterior y alternativa de configuración anterior. Las extensiones se retiran por ensamblaje. Una migración de índice o registro requiere conservar lectura anterior hasta probar reversión. [Compatibilidad Go](https://go.dev/blog/module-compatibility)

### Proveedores y referentes



| Destino | Evaluación |
|---|---|
| Bedrock / SageMaker | Bedrock separa runtime y servicios administrados. SageMaker requiere un codec del modelo desplegado antes de ofrecer un puerto neutral. [Converse](https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html) · [InvokeEndpoint](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_runtime_InvokeEndpoint.html) |
| OpenAI / Azure OpenAI / Microsoft Foundry | Calificar Chat Completions y embeddings del adaptador existente. Responses es otro contrato. Verificar nombre de despliegue, autenticación, API y endpoint de cada entorno Azure/Foundry. [OpenAI](https://developers.openai.com/api/reference/resources/chat) · [Azure](https://learn.microsoft.com/en-us/azure/foundry-classic/openai/how-to/switching-endpoints) |
| Anthropic / Gemini / Vertex AI | Los endpoints compatibles pueden cubrir un subconjunto. Calificar roles, herramientas, JSON, uso, credenciales y cierre por operación. [Anthropic](https://docs.anthropic.com/en/api/openai-sdk) · [Gemini](https://ai.google.dev/gemini-api/docs/openai) · [Vertex AI](https://cloud.google.com/vertex-ai/generative-ai/docs/multimodal/call-vertex-using-openai-library) |
| Ollama / vLLM / modelos locales | Reutilizar el endpoint compatible en operaciones probadas. Registrar versión de servidor, modelo y opciones efectivas. [Ollama](https://docs.ollama.com/api/openai-compatibility) · [vLLM](https://docs.vllm.ai/en/latest/serving/openai_compatible_server/) |

pgvector y S3 Vectors cubren los entornos ya representados. OpenSearch puede aportar recuperación híbrida desde [su adaptador AWS](../aws/opensearch). Redis Vector Search merece evaluación si ya existe Redis y se comprueban filtros e índices. Pinecone, Qdrant, Milvus y Weaviate pueden integrarse externamente, con pruebas de filtrado, distancia, orden y borrado antes de proponer su incorporación al catálogo.

| Referente | Decisión aprovechable | Costo que conviene evitar |
|---|---|---|
| LangChain | Separación de mensajes, herramientas e integraciones. | Mantener un catálogo de gran amplitud. [LangChain](https://docs.langchain.com/oss/python/langchain/overview) |
| LangGraph | Checkpoints e interrupción explícita. | Introducir un runtime de grafos y replay en todo consumidor. [LangGraph](https://docs.langchain.com/oss/python/langgraph/overview) |
| LlamaIndex | Separar ingesta, recuperación y citas. | Un modelo documental universal. [LlamaIndex](https://docs.llamaindex.ai/) |
| Semantic Kernel | Contratos de plugins separados de la ejecución. | Registro global para aplicaciones con wiring directo. [Semantic Kernel](https://learn.microsoft.com/en-us/semantic-kernel/overview/) |
| Spring AI | Configuración práctica y adaptadores modulares. | Autoconfiguración que oculte precedencia y dependencias. [Spring AI](https://docs.spring.io/spring-ai/reference/) |
| LangChainGo | Ejemplos de composición en Go. | Duplicar integraciones de otro catálogo. [LangChainGo](https://github.com/tmc/langchaingo) |
| Genkit | Flujos, herramientas y evaluación en Go. | Adoptar el runtime para usar solo una técnica de testing. [Genkit](https://genkit.dev/docs/go/) |
| Eino | Composición de componentes y streams. | Aumentar superficie y ciclo de vida para flujos simples. [Eino](https://github.com/cloudwego/eino) |
| OpenAI Agents SDK | Herramientas, delegación y controles observables. | Hacer obligatorias sesiones y handoffs. [OpenAI Agents SDK](https://openai.github.io/openai-agents-python/) |
| AWS Strands Agents | Hooks, límites y personalización del ciclo. | Mantener un runtime propio de ejecución aislada. [Strands](https://strandsagents.com/) |
| Amazon Bedrock AgentCore | Runtime, memoria y sesiones como servicios opcionales. | Acoplar los puertos neutrales al formato administrado. [AgentCore](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/harness-models.html) |
| Haystack | Recuperadores comprobables y componibles. | Un DSL general para un pipeline pequeño. [Haystack](https://docs.haystack.deepset.ai/) |
| LiteLLM | Gateway externo para cuotas, presupuestos y rutas. | Otra capa de red y reintentos que conciliar. [LiteLLM](https://docs.litellm.ai/) |
| MCP | Contrato interoperable de recursos, herramientas y prompts. | Reimplementar el SDK de transporte, sesiones y negociación. [MCP Go](https://github.com/modelcontextprotocol/go-sdk) |



Para Bedrock, IAM y firma se resuelven en la sesión. SageMaker necesita conocer el contrato de endpoint. OpenAI compatible admite credenciales inyectadas y endpoint de chat y embeddings separados. En Azure comprobar despliegue y mecanismo de token, en Vertex la renovación de identidad y en Anthropic/Gemini los requisitos nativos de roles, herramientas y credenciales. Para local o privado verificar autenticación y aislamiento de red por servidor. La existencia del adaptador y ejemplos acredita interés de integración Bedrock y OpenAI compatible. Para los demás, demanda compartida y coste real quedan sin demostrar. Mantener SDK específicos en módulos opcionales. Los referentes de la tabla se reutilizan del diagnóstico como patrones, sin agregar sus runtimes.

Para cada almacén evaluar upsert, borrado repetido, filtros, visibilidad tras escritura, aislamiento de claves, páginas, tamaño de lote y orden con empates. El contrato actual usa distancia coseno ascendente y valida vectores finitos de dimensión 1–4096 y no nulos, con límite de 1–100 resultados. Comparar producto punto con vectores normalizados y documentar signo y orientación. L2 y ranking híbrido requieren semántica propia. Evitar sumar scores heterogéneos. OpenSearch o Redis requieren prueba de índice y filtros. Pinecone, Qdrant, Milvus y Weaviate quedan como candidatos externos con paridad sin verificar.

## Verificación

**Histórico.** La [ejecución anterior](generative-ai-technical-analysis.md) sobre este mismo commit usó workspace y race, con exclusión de integraciones reales. Los resultados siguientes son independientes.

**Actual.** Go 1.27.5 darwin/arm64. Se ejecutaron `git status -sb`, `git rev-parse HEAD`, `git diff --stat 2aa79f61beea92f3d03f0a4623f7df10c1566530 HEAD`, `go version` y consultas locales de tags y fuentes. En la raíz de cada módulo de esta tabla se ejecutó:

```sh
GOWORK=off GOPROXY=off GO_ENGINE_AWS_EMULATOR_ENDPOINT= GO_ENGINE_TEST_OLLAMA_ENDPOINT= go test -mod=readonly -race -count=1 -v ./...
```

| Módulo | Salida | Líneas PASS, incluidas subpruebas | Omitidas |
|---|---|---|---|
| llm | 0 | 6 | Ninguna |
| llm/bedrock | 0 | 7 | TestBedrockProvider y TestChatAWSEmulator |
| llm/openai | 0 | 19 | TestOllamaChat |
| llm/otel | 0 | 4 | Ninguna |
| engine/providers/aws/bedrock | 0 | 4 | Ninguna |
| resilience | 0 | 28 | TestStressForeignInterfaces |

Se usó caché de módulos existente y acceso a loopback. La compilación aislada puede usar versiones declaradas diferentes del checkout y no acredita resolución nueva desde proxy. El primer acceso Docker estuvo restringido. Con permiso de lectura, `docker ps --format '{{.Image}}'` y `docker image inspect b279c01f4cfb --format '{{.RepoTags}} {{.Id}}'` identificaron localstack/localstack:3, imagen sha256:b279c01f4cfb8f985a482e4014cabc1e2697b9d7a6c8c8db2e40f4d9f93687c7. No se ejercitó el servicio ni se acreditó equivalencia con AWS Emulator de CI. Tampoco se ejecutaron proveedores reales, carga, campañas fuzz, estrés, suite global ni las nuevas pruebas propuestas. Las consultas oficiales de la revisión corresponden al 19 de diciembre de 2026. Las referencias tecnológicas retomadas del diagnóstico conservan su alcance original.

**Casos existentes útiles.** [TestOpenRequiresNamedModel](../engine/providers/aws/bedrock/provider_test.go) comprueba ausencia de configuración del modelo seleccionado, sin demostrar A/B exitoso. [TestStructuredMetadataAndClassifications](../llm/openai/turn_test.go), [TestToolTurnAndStream](../llm/bedrock/turn_test.go), [TestStreamAbortAndTruncation](../llm/openai/chat_test.go), [TestTurnTelemetryOmitsContent](../llm/otel/otel_test.go) y [TestRetryAfterBudgetAndPermit](../resilience/resilience_test.go) cubren partes del contrato. Para cerrar G1–G8, ejecutar las filas de trazabilidad en ambos adaptadores, un proveedor limitado y un transporte con contador. Registrar orden de eventos, parámetros, llamadas y motivo de fin. Un fake cubre el caso de uso, un servidor de fixture cubre el protocolo y la integración real acredita soporte del destino.

### Escenarios que cruzan módulos

| Caso | Composición y cambio mínimo | Prueba propuesta y límite |
|---|---|---|
| Facturas | S3 exacto, Textract de una página o trabajo asíncrono con ID y páginas, StructuredProvider y durable. El consumidor conserva taxonomía, aritmética exacta y política de reproceso | Emulador para versión y redelivery, fixtures para extracción e inferencia y corpus real voluntario. Dos modelos y rechazo filtrado sin segunda llamada |
| Asistente | G3/G4, permisos de usuario y generación del índice. Cache.GetOrLoad con clave de tenant, ACL, fuente, modelo, esquema y prompt | Revocar durante lectura, rechazar escritura tardía y borrar resúmenes. Verificar que un falso positivo de caché semántica no revele información |
| Soporte financiero | G5 y agentes administrados cuando corresponda. Límites de turnos, aprobación y memoria versionada | Dos escrituras concurrentes, caída tras efecto, aprobación alterada y expiración. Bloquear reenvío incierto |
| Enrutamiento | M1–M6 y G6. Política del consumidor por calidad, latencia, coste y residencia | Fallo de control obligatorio cierra todas las rutas. Una rama lenta pierde capacidad al cancelar, consumo ya efectuado se concilia |
| Documentos por eventos | S3, SQS, polling o Lambda, inbox y outbox. Reutilizar handler tipado con identidad de evento estable | Duplicar evento, interrumpir persistencia y caer después de commit antes de ACK. Reentrega verifica efecto único local. Agotar redrive a DLQ para fallos persistentes |
| Pagos y facturación | Reutilizar retry y reservas, S3 condicional y secreto inmutable. El consumidor decide conciliación del PSP y versión documental | Perder respuesta y recuperar por referencia. Ningún failover ante pago incierto. Independiente de llm |

### Protocolo de medición pendiente

Para las tres columnas comparar el mismo destino, región, payload, versión de transporte, timeout, perfil de carga y máquina. Separar fixture local del coste remoto. Tomar muestras en frío y caliente, concurrencia individual y hasta saturación, mensajes cortos y cercanos al límite, lectores normales y lentos, lotes de 1 y N. Publicar tamaño, concurrencia, repeticiones y dispersión efectivas. Las columnas son diseños de experimento pendientes de ejecución.

| Métrica | SDK directo | Actual | Propuesto | Método y criterio |
|---|---|---|---|---|
| p50 / p95 | Invoke o Converse | Puerto | Resolver | Histogramas pareados por operación, contrastar SLO |
| Primer fragmento | Primer delta útil | Callback | Generación fijada | Medir desde admisión, distinguir token de chunk |
| Throughput | Llamadas/s | Elementos/s | Elementos útiles/s | Igual lote, errores y presión |
| Memoria | Pico de transporte | Payload y base64 | Buffers acotados | Perfil de heap con adjuntos y cancelación |
| Asignaciones | Codec SDK | Validación local | Esquema reutilizado | Benchmem por operación y bytes |
| Goroutines | Basal | Tras cerrar | Tras drenar | Perfil antes y después de estabilizar, detectar acumulación |
| Inicialización | Crear cliente | New/Open | Resolver frío/caliente | Medir I/O de metadatos aparte |
| Recarga | Reconstrucción | Reinicio | Publicación y drenaje | Latencia y tiempo de coexistencia A/B |
| Envíos | Transporte | Wrapper | Presupuesto compartido | Contador por destino y correlación G6 |
| Entrada / salida | Usage nativo | Summary | Registro por intento | Comparar separados y ausentes, registrar caché aparte |
| Binario | Ejecutable mínimo | Mismo flujo | Extensiones opt-in | Igual toolchain y flags, bytes del artefacto |
| Dependencias | Grafo SDK | Import del puerto | Con y sin extensión | go list -deps, módulos transitivos y consumidor sin replace |

Probar fuzz de JSON, argumentos y eventos fragmentados, desconexiones, saturación y cierre. Para separar overhead, comparar fixtures pareados y medir latencia remota aparte. En RAG, recall@k es la fracción de fuentes relevantes autorizadas recuperadas. Medir precisión como citas que respaldan afirmaciones sobre citas emitidas, cobertura sobre afirmaciones verificables, abstención correcta y latencia por selectividad del filtro. Medir aparte consultas sin evidencia y exigir cero divulgaciones ajenas. Para facturas, registrar validez de esquema, exactitud por campo, clasificación por categoría, consistencia de importes, rechazo, reproceso y coste por documento aceptado, incluidos fallos. Umbrales pendientes de línea base, tolerancia de negocio y coste de error.

## Discusión

| Pregunta | Alternativas, evidencia faltante y riesgo |
|---|---|
| ¿Quién mantiene capacidades y portabilidad? | Evidencia por adaptador o catálogo externo por entorno. Medir modelos nuevos y conflictos antes de comprometer compatibilidad amplia |
| ¿Es necesaria recarga? | Reinicio controlado o generaciones. Medir frecuencia de cambios y streams activos para evitar complejidad sin demanda |
| ¿Qué herramientas pueden repetirse? | Idempotencia, consulta o revisión manual. Exigir vigencia y garantías de consistencia antes de automatizar |
| ¿Cuotas distribuidas? | Admisión local o reserva coordinada. Medir concurrencia, gasto desconocido y tolerancia a sobreconsumo |
| ¿Qué adaptadores y módulos mantener? | Ejemplo externo o módulo calificado. Exigir consumidores independientes, responsable del contrato y cobertura real antes de sumar SDK |
| ¿Cómo evaluar calidad? | Métricas deterministas, juez y revisión humana. Estimar desacuerdos y coste por clase de error antes de fijar umbral |

### Respuestas finales

- **Modelo.** Texto, historial, streaming, herramientas, argumentos y adjuntos permiten cambiar el ID si se conserva la ruta, roles, límites y controles. JSON exige Any en el camino Bedrock actual. Para otro mecanismo G1/M5 requiere codec y pruebas de esquema. Audio o generación de imagen requieren puertos especializados. Embeddings Titan necesitan otro codec para otro modelo y G3 exige un índice compatible. La [matriz](#portabilidad) distingue reinicio, pruebas A/B e integración real.
- **Extensibilidad.** Un tercero puede publicar un adaptador propio. Para texto síncrono o turnos parciales conviene una interfaz del consumidor de un solo método. Faltan suites compartidas de calificación.
- **Simplicidad.** El consumidor puede prescindir del motor, MCP, agentes y telemetría. El módulo llm incluye validación de esquemas. Medir antes de dividirlo.
- **Aprovechamiento.** Ya existen validación tipada, callbacks, lotes, recuperación y composición de configuración, concurrencia, retry, caché y persistencia.
- **Generalización.** Admisión ponderada, consumo incierto, contratos externos y recarga de clientes tienen aplicaciones en pagos y documentos. Reutilizar mecanismos actuales antes de ampliar superficie.
- **Frontera.** Mantener en el producto taxonomías, autorización, calidad, precios y decisión de reconciliar. Delegar runtimes generales de agentes y grafos cuando sus garantías lo ameriten.
- **Mantenimiento.** Un catálogo universal obligatorio, SDK propios de MCP o una interfaz vectorial con todas las operaciones crean deuda de compatibilidad sin demanda acreditada.
- **Experiencia.** Dos puertos separados en RAG, una guía de elección de operaciones, pruebas de contrato reutilizables y errores con precedencia explícita eliminan decisiones repetidas del integrador.
- **Identidad.** Las extensiones opcionales preservan el uso independiente y la adaptación nativa si el núcleo sigue sin incorporar los SDK de proveedores y los controles de producto permanecen explícitos.
