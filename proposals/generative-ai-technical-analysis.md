# Análisis técnico de go-engine para aplicaciones empresariales de IA generativa

Revisión analizada: `2aa79f61beea92f3d03f0a4623f7df10c1566530`. Informe de análisis para discusión del equipo. Las propuestas son hipótesis de diseño. El alcance, las prioridades y la planificación corresponden al equipo de ingeniería.

## Resumen ejecutivo

go-engine ya ofrece puertos independientes para chat, JSON tipado, turnos con herramientas y embeddings. Cuenta con adaptadores Bedrock y OpenAI compatibles, decoradores de telemetría, almacenamiento vectorial y primitivas de concurrencia, resiliencia, mensajería y persistencia. Los adaptadores funcionan con dependencias explícitas y pueden consumirse sin el builder. Conviene conservar esa propiedad y el catálogo como fuente de versiones y límites de los módulos. [Instrucciones](../CLAUDE.md) · [Módulos independientes](../docs/adr/0002-independent-modules.md) · [Configuración explícita](../docs/adr/0003-explicit-configuration.md) · [Catálogo](../modules.tsv) · [Publicación](../RELEASING.md)

La brecha central es la **compatibilidad por operación y modelo**. Un identificador selecciona el destino de Bedrock. La construcción actual no acredita que el destino conserve roles, herramientas, streaming, requisitos de salida ni políticas. La ruta JSON fuerza una llamada de herramienta y embeddings implementa un formato específico de Titan V2. Dos modelos pueden ser intercambiables para texto y exigir otra estrategia para JSON o un índice separado para embeddings. [Cliente AWS](../aws/bedrock/bedrock.go) · [Embeddings AWS](../aws/bedrock/embed.go)

Los contratos de protocolo, fallos parciales, validación previa, telemetría por intento y composición segura son problemas reutilizables. El respaldo documental de una respuesta, los permisos de herramientas, la aprobación humana, las reglas fiscales y la conciliación de efectos pertenecen a cada aplicación. La evidencia revisada favorece extensiones pequeñas y ejemplos frente a mantener un runtime general de agentes, un motor de grafos o un almacén vectorial universal.

## Alcance y evidencia

Se revisaron código, contratos, README, catálogo, ADR, pruebas y ejemplos en la revisión indicada, y la copia local de `invoice-intake` en `da7bd4b` como referencia de consumo. Las versiones del catálogo son declaraciones de esa revisión. La disponibilidad de cada versión en el proxy no se comprobó.

En Go `1.27.5 darwin/arm64`, con caché de compilación temporal, `GOPROXY=off` y acceso a loopback, se ejecutó:

```sh
GOPROXY=off go test -race -mod=readonly -count=1 \
  ./llm/... ./llm/bedrock/... ./llm/openai/... ./llm/otel/... \
  ./vector/... ./vector/pgvector/... ./vector/s3/... \
  ./aws/bedrock/... ./aws/bedrockagent/... ./aws/knowledgebase/... ./aws/guardrails/... \
  ./engine/providers/aws/bedrock/... ./examples/rag/... ./examples/document-ai/... \
  ./retry/... ./resilience/...
```

Resultado final: código de salida `0`. Los intentos iniciales encontraron restricciones de la caché y del uso de sockets. La ejecución final acredita las pruebas locales y los fixtures de protocolo aplicables. AWS Emulator, AWS real, Ollama con pgvector, la validación integral del repositorio, el rendimiento, la calidad y los costos quedaron sin comprobar. Las pruebas de ejemplos habilitadas mediante variables de entorno permanecieron fuera de esta ejecución. [Pruebas RAG](../examples/rag/main_test.go) · [Pruebas documentales](../examples/document-ai/main_test.go)

## Matriz de cobertura y trazabilidad

**I** = Implementado · **P** = Parcialmente implementado · **A** = Ausente · **C** = Disponible mediante composición · **V** = Requiere validación. El estado describe la revisión actual. Las recomendaciones de alcance están en una columna independiente. Cada caso de aceptación es propuesto, aunque pueda apoyarse en pruebas existentes. La primera parte del caso fija la precondición y la entrada. El resultado esperado incluye el fallo que debe impedirse.

| ID | Comportamiento y estado | Evidencia, brecha y alcance | Caso de aceptación y pregunta pendiente |
|---|---|---|---|
| 3.1a | **I**. Chat con roles, opciones y contexto. | `ChatProvider` y `TurnProvider`. Una función `Ask` es opcional si elimina código repetido sin ampliar el puerto. [Chat](../llm/chat.go) · [Turnos](../llm/turn.go) | Con un fixture, enviar sistema y varios turnos. Conservar roles y orden. ¿Cuántos consumidores requieren una función abreviada? |
| 3.1b | **P**. JSON tipado, esquema, validación y metadatos. | `ConverseJSONWithUsage` ya cumple la función de generación tipada. Ampliar estrategias y paridad de errores preservando la API actual. [Structured](../llm/structured.go) · [Bedrock](../aws/bedrock/bedrock.go) | Inyectar truncamiento, JSON inválido, rechazo y fallo semántico. Cada error debe distinguirse y el resultado debe rechazarse. ¿Qué proveedores informan el motivo de forma fiable? |
| 3.1c | **P**. Cancelación, escape nativo y operaciones asíncronas. | Bedrock expone `Raw()`. Los trabajos remotos de inferencia requieren un contrato separado de los goroutines locales. [Bedrock](../aws/bedrock/bedrock.go) · [OpenAI](../llm/openai/openai.go) | Cancelar una llamada o stream. Si existe un trabajo remoto, distinguir cancelar la espera de cancelar el trabajo. ¿Quién necesita inferencia batch persistente? |
| 3.2a | **C**. Plantillas y prompts versionados. | Componer structs, `embed.FS`, `text/template` y roles. Validar datos antes de renderizar. [Mensajes](../llm/chat.go) | Probar datos válidos, omitidos y texto con apariencia de instrucción. Los omitidos no llegan al modelo y el texto conserva su rol de usuario. ¿Quién aprueba cada versión? |
| 3.2b | **A**. Prompt Management y estimación portable. | Integrar Prompt Management en un adaptador AWS si hay demanda. Selección de ejemplos, contexto y estimación dependen del consumidor. [Converse y Prompt Management](https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html) | Comparar prompt local y administrado. Configurar un campo incompatible y observar un error explícito. ¿Basta el SDK nativo? |
| 3.3a | **P**. Orden y errores parciales en lotes. | OpenAI compatible envía un lote. Bedrock adapta una invocación por elemento. El puerto conserva orden y uso opcional, sin resultados parciales indexados. [Puerto](../llm/embed.go) · [OpenAI](../llm/openai/embed.go) · [Bedrock](../llm/bedrock/embed.go) | Fallar en el segundo de tres elementos. Una extensión parcial debe correlacionar índices y reenviar solo los fallidos. ¿Justifica el caso un puerto adicional? |
| 3.3b | **P**. Compatibilidad de vectores. | Validación de dimensión existente. Identificar espacio por modelo, revisión, dimensión y preprocesamiento. La normalización y la multimodalidad requieren contratos verificables. [Validación](../vector/vector.go) | Probar dos modelos de igual dimensión. Separar índices, reindexar y revertir el puntero de lectura. ¿Qué identidad estable publica el proveedor? |
| 3.4a | **I**. Upsert, coseno, filtro de igualdad y borrado. | Conservar `vector.Store`. Lotes, índices, paginación administrativa, híbrido y otras distancias pueden ser extensiones o API nativa. [Puerto](../vector/vector.go) · [pgvector](../vector/pgvector/pgvector.go) · [S3 Vectors](../vector/s3/s3.go) | Suite común para upsert, orden fuera de empates, tolerancia de distancia y borrado repetido. ¿Qué extensiones tienen demanda común? |
| 3.4b | **P**. Filtros y ámbito de tenant. | pgvector filtra en SQL. El consumidor establece identidad y ámbito confiables en todos los accesos. Medir el recall con índices aproximados y filtros selectivos. [SQL](../vector/pgvector/pgvector.go) · [pgvector](https://github.com/pgvector/pgvector) · [RLS](https://www.postgresql.org/docs/current/ddl-rowsecurity.html) | Indexar documentos similares de A y B. La búsqueda de A solo devuelve A y un borrado de A conserva B. ¿Separación física, RLS o ámbito obligatorio por adaptador? |
| 3.5a | **C**. Recuperación administrada o propia. | Knowledge Bases aporta fragmentos y citas; el ejemplo compone embeddings y búsqueda. El corpus determina chunking, deduplicación, híbrido y reordenamiento. [Knowledge Bases](../aws/knowledgebase/knowledgebase.go) · [RAG](../examples/rag) | Medir recall@k con corpus etiquetado y una línea base exacta. ¿Quién mantiene relevancia y permisos? |
| 3.5b | **P**. Citas, evidencia y revocación. | Las citas estructuradas son una base. La pertenencia de una cita a la lista no verifica el respaldo de la afirmación. [Citas administradas](../aws/knowledgebase/knowledgebase.go) | Probar consulta respondible, sin evidencia y con fuente revocada. Exigir cita autorizada, abstención o fallo según política. ¿Qué respaldo resulta suficiente para el producto? |
| 3.6a | **I**. Invocación del agente administrado y retorno de control. | El adaptador permite sesión, acción y resultado correlacionados. AgentCore tiene un borde propio de ciclo de vida. [Agente](../aws/bedrockagent/agent.go) · [Prueba](../aws/bedrockagent/agent_test.go) · [AgentCore](https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/harness-models.html) | Reanudar con el identificador correcto y rechazar el incorrecto. ¿Se necesita Runtime, Memory o un agente ya desplegado? |
| 3.6b | **C**. Agentes propios, duración y presupuestos. | Componer turnos, persistencia, inbox y outbox. La planificación, objetivos y delegación pertenecen a la aplicación o un runtime externo. [Turnos](../llm/turn.go) · [ADR SQL y entrega](../docs/adr/0004-sql-transactions-and-delivery.md) | Interrumpir tras el efecto antes de persistir y agotar el presupuesto. Conciliar el efecto y detener nuevas acciones. ¿Qué herramientas permiten consultar su resultado? |
| 3.7a | **I**. Solicitud de herramienta tipada y correlación. | `Tool`, `ToolCall`, `TurnRequest` y `ValidateToolCalls` cubren el contrato base. [Turnos](../llm/turn.go) | Probar dos llamadas, argumentos fragmentados y esquema inválido. Entregar solo solicitudes con argumentos completos y válidos. ¿Conviene compilar el esquema al registrar? |
| 3.7b | **C**. Ejecución, aprobación y deduplicación. | La aplicación autoriza y asocia la aprobación a identidad, versión, acción y argumentos exactos. Reutilizar límites, plazos y primitivas de persistencia. | Repetir un ID con argumentos iguales y diferentes. Reutilizar el resultado en el primer caso, rechazar el conflicto en el segundo. ¿El destino ofrece idempotencia propia? |
| 3.8 | **A**. MCP. | SDK oficial de Go para cliente/servidor. Un puente opcional puede integrar herramientas fuera de `llm`. STDIO requiere control del proceso y su entorno. Streamable HTTP requiere autenticación, validación, sesiones y negociación. [SDK Go](https://github.com/modelcontextprotocol/go-sdk) · [Especificación](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/transports/streamable-http.mdx) | Reconectar con permisos revocados o esquemas cambiados. Renegociar y desautorizar llamadas obsoletas. ¿Se requiere cliente, servidor o ambos? |
| 3.9 | **C**. Historial y memoria. | Componer PostgreSQL/DynamoDB para historial versionado, Redis o memoria local para estado efímero y vectores para recuperación derivada. Mantener retención, resúmenes y borrado coordinado en la aplicación. [Turnos](../llm/turn.go) | Escribir concurrentemente y borrar con un indexador en curso. Comprobar consistencia, aislamiento y ausencia de resurrección. ¿Qué plazo toleran índices y backups? |
| 3.10 | **C**. Enrutamiento, fan-out, fan-in y flujos. | Componer `concurrency`, `resilience` y `engine.Stack`. Un grafo durable introduce semántica propia de checkpoints y replay. [Concurrency](../concurrency) · [Resilience](../resilience) · [Engine](../engine) | Ejecutar ramas lenta, fallida y útil con reserva compartida. Cancelar perdedoras y conciliar uso. ¿El fan-out compensa su costo frente a fallback secuencial? |
| 3.11 | **P**. Guardrails, filtrado y validación. | AWS representa decisión y hallazgos. Una interfaz pequeña puede evaluar entrada y salida. IAM, residencia, PII, autorización y fail-closed necesitan política explícita. [Guardrails](../aws/guardrails/guardrails.go) · [Pruebas](../aws/guardrails/guardrails_test.go) | Indisponer un control obligatorio. Bloquear solicitud y fallback que lo omita, y comprobar ausencia de contenido sensible. ¿Qué controles admiten degradación? |
| 3.12a | **P**. Entradas multimodales. | `Part` y mapeos por proveedor. Verificar MIME, tamaño y referencias con permisos antes de inferir. Evitar materialización ilimitada. [Part](../llm/turn.go) · [Bedrock](../llm/bedrock/turn.go) · [OpenAI](../llm/openai/turn.go) | Enviar PDF con MIME discordante, objeto sobredimensionado y referencia sin permiso. Rechazar temprano y cerrar el cuerpo. ¿Qué resolutores de archivos se requieren? |
| 3.12b | **C**. Extracción y transcripción especializadas. | Textract tiene flujo asíncrono paginado y Transcribe es un módulo independiente. TTS, audio generativo, video e imagen de salida ameritan puertos propios si aparece semántica común. [Textract](../aws/textract/async.go) · [Transcribe](../aws/transcribe) | Extraer PDF multipágina, comprobar procedencia y cancelar solo la espera. ¿Qué formatos justifican una suite portable? |
| 3.13 | **P**. Streaming y liberación. | Callbacks, fragmentos de herramientas y resumen final. Completar paridad de cancelación, buffers, desconexión y salida parcial. SSE y WebSocket pertenecen al adaptador de entrada. [Bedrock](../llm/bedrock/turn.go) · [Pruebas OpenAI](../llm/openai/turn_test.go) | Recibir el primer fragmento antes del fin, ralentizar y cancelar el consumidor. Observar cierre, estado parcial y cero duplicados o goroutines retenidas. ¿Hace falta un iterador adicional? |
| 3.14 | **A**. Harness general de evaluación. | `llmtest` prueba contrato. Un harness opcional registraría dataset, rúbrica, versión y repeticiones. Los criterios de calidad pertenecen al producto. [Fakes](../llm/llmtest) | Comparar dos versiones sobre conjunto reservado, repeticiones y juicio humano/automático. Reportar variabilidad y desacuerdos. ¿Qué umbral tiene sentido por caso de uso? |
| 3.15 | **P**. Uso, costo y presupuesto. | El uso puede estar ausente. Tarifas externas versionadas y reservas atómicas distribuidas permiten separar estimado, reservado, confirmado y desconocido. [Usage](../llm/chat.go) | Enviar llamadas concurrentes cerca del límite y una sin uso informado. Verificar admisión, conciliación y ausencia de un cero inventado. ¿Se exige admisión estimada o control de gasto confirmado? |
| 3.16 | **C**. Caché exacta. | Reutilizar `GetOrLoad`. El consumidor fija tenant, permisos, modelo, prompt, esquema, datos y TTL. Caché semántica y caché nativa del prompt requieren garantías separadas. [Cache](../cache/cache.go) | Cambiar cada componente manteniendo la consulta. Comprobar aislamiento e invalidación de derivados. ¿Qué datos pueden conservarse? |
| 3.17 | **P**. Observabilidad GenAI. | Decoradores para estructurado, turnos y embeddings. Completar cobertura de chat, separación lógico/físico, tiempo al primer fragmento, cardinalidad y revisión de convenciones. [Decorador](../llm/otel/otel.go) · [Omisión de contenido](../llm/otel/otel_test.go) · [Convenciones GenAI](https://github.com/open-telemetry/semantic-conventions-genai) | Reconstruir retry y fallback mediante una traza, sin conteo doble ni prompts o argumentos. ¿Qué revisión de convenciones se fija? |
| 3.18 | **C**. Retry, breaker, bulkhead, cuotas y cancelación. | `retry.WithRetryAfter` complementa una política autorizada. `resilience` prueba presupuesto, liberación de permiso y exclusión de errores ambiguos. Documentar coordinación con el SDK y límites de tokens. [Retry](../retry/retry.go) · [Pruebas](../resilience/resilience_test.go) | Inyectar 429, 503, timeout ambiguo y cancelación. Contar llamadas físicas, permiso ocupado y tiempo. ¿Qué capa ejecuta el retry por cliente? |
| 3.19 | **P**. Proveedores y compatibilidad. | Bedrock y OpenAI compatible cubren el contrato observado. Calificar cada destino y operación antes de prometer portabilidad. [Bedrock](../llm/bedrock) · [OpenAI](../llm/openai) | Dos adaptadores completos y uno limitado pasan la misma suite aplicable y rechazan requisitos ausentes. ¿Qué divergencia amerita cliente propio? |
| 3.20 | **P**. DX, inyección y YAML. | Provider de instancias AWS, configuración explícita e inyección directa. Conviene documentar un ensamblaje equivalente y su precedencia. [Provider](../engine/providers/aws/bedrock/provider.go) · [Configuración](../docs/adr/0003-explicit-configuration.md) | Probar valores equivalentes, omitidos, cero y conflictos. Obtener el mismo request y diagnósticos sin secretos. ¿Se requiere recarga o basta redeploy? |
| 3.21 | **P/V**. Cambio de identificador al construir; compatibilidad real pendiente. | Ver recorrido, matriz por operación y M1–M6. | Ejecutar el mismo binario con A/B por YAML y DI. Conservar contratos y medir calidad por separado. |

Las funciones básicas ya implementadas se concentran en 3.1, 3.4, 3.6 y 3.7. Las garantías ampliadas son parciales en 3.3–3.7, 3.11–3.13, 3.15 y 3.17–3.21. Predomina composición en 3.2, 3.5, 3.9, 3.10, 3.16 y 3.18. MCP y un harness general de evaluación están ausentes. Calidad con modelos reales, aislamiento bajo carga y rendimiento permanecen sin verificar. La deduplicación del efecto se evalúa en 3.7b y se reutiliza en agentes y orquestación.

## Cambio de modelo y trazabilidad M1–M6

`engine/providers/aws/bedrock.Open` decodifica la instancia de `aws.bedrock.instances` y crea el cliente AWS. La alternativa por DI llama a `aws/bedrock.New`. El constructor valida y copia la configuración, aplica defaults y crea el cliente del SDK. `llm/bedrock.New` envuelve ese cliente. Chat y turnos leen su identificador. JSON utiliza `ToolChoiceMemberAny`. Embeddings verifica Titan V2 y usa `InvokeModel`. Los clientes ya inyectados conservan su configuración. [Provider](../engine/providers/aws/bedrock/provider.go) · [Cliente](../aws/bedrock/bedrock.go) · [Turnos](../llm/bedrock/turn.go) · [Embeddings](../aws/bedrock/embed.go)

Un fixture puede capturar el mismo request al pasar `model_id: A` y `model_id: B` por YAML o leer el mismo valor en DI. El mismo binario debe cargar el valor externamente. El resumen de Bedrock refleja el identificador configurado y por sí solo no acredita el modelo físico tras un perfil. La comprobación con modelos reales demanda permisos, región, modalidad y operación verificadas. [Converse](https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html) · [Perfiles](https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html)

| Operación | Solicitado, efectivo y capacidad | Parámetros, ruta y alternativas | Clasificación, reinicio y evidencia |
|---|---|---|---|
| Texto | A → B, mismo entorno y soporte de roles y Converse. | `Converse`, tokens y temperatura compatibles. | **Solo identificador** condicionado. Reconstruir cliente; A/B real pendiente. |
| Texto en streaming | A → B, misma región/perfil compatible con streaming. | `ConverseStream`. Ningún reenvío tras publicar contenido. | **Solo identificador** condicionado. Reconstruir cliente; fixtures existentes y real pendiente. |
| JSON | A → B, esquema y garantía de salida conservados. | Actual `ToolChoiceMemberAny`; posible `outputConfig.textFormat` con esquema admitido y validación local. | **Solo identificador** si se conserva estrategia. **Adaptador necesario** para otra ruta. **Incompatible** sin equivalencia. |
| Herramientas | A → B, correlación y selección compatibles, incluidos argumentos parciales cuando proceda. | Converse/ConverseStream. Afinidad de sesión si hay llamadas pendientes. | **Solo identificador** condicionado; reconstrucción y prueba real pendiente. |
| Embeddings | Titan V2 → otro modelo o dimensión. | `InvokeModel` específico y migración de generación del índice. | **Adaptador necesario** para otro formato; **configuración adicional** para dimensión; **incompatible** mezclar espacios. |
| Perfil, región o proveedor distintos | El solicitado debe registrarse. El efectivo se registra si existe evidencia. | Cambian endpoint, credenciales, residencia, IAM o protocolo. | **Configuración adicional** o **adaptador necesario**. Reinicio o recarga de aplicación; validación por entorno. |

| ID | Estado y decisión a evaluar | Evidencia y aceptación |
|---|---|---|
| **M1** | **P**. Combinar metadatos oficiales, catálogo versionado y configuración explícita. Registrar modelo, perfil, región, operación, revisión, fuente, vigencia y estado confirmado, ausente o desconocido. Declarar requisitos del caso una sola vez. | Probar modelo nuevo, evidencia vencida y falta de permisos. Capacidad obligatoria desconocida detiene el envío. ¿Quién mantiene la evidencia? [GetFoundationModel](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_GetFoundationModel.html) |
| **M2** | **P**. Traducir solo equivalencias de roles, temperatura, top-p, tokens y herramientas demostradas para la operación. Distinguir omitido de cero explícito. | Capturar las tres variantes y rechazar requisitos no equivalentes. Configurar explícitamente cualquier omisión de una opción opcional. |
| **M3** | **P**. Separar comprobaciones locales, metadatos y prueba remota opt-in con datos sintéticos. Validar tamaño y contenido por solicitud. | Configuración inválida falla antes del transporte. Permisos insuficientes se diagnostican antes de inferencia. Registrar qué comprobación se ejecutó. |
| **M4** | **A**. Recarga por generaciones con publicación atómica, afinidad por operación, drenaje y reversión. Componer primero en el dueño del ciclo de vida. | Abrir stream en A, activar B, rechazar C y revertir a A con `-race`. El stream sigue en A y las nuevas operaciones usan la generación publicada. ¿Cómo convergen las réplicas? |
| **M5** | **P**. Rutas fijas actuales. Elegir antes del envío entre Converse, ConverseStream, InvokeModel e InvokeModelWithResponseStream con codecs comprobados. | Fixtures por ruta y pruebas opt-in. El caso solo-texto rechaza herramientas o JSON obligatorio si no hay equivalencia. [JSON estructurado de Bedrock](https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html) |
| **M6** | **C**. Filtrar fallback por contrato, autorización, residencia, guardrail y presupuesto. Detener ante denegación, salida publicada o efecto incierto. | Simular 429, 503, denegación, plazo y desconexión posfragmento. Medir envíos, fragmentos visibles y costo; sin rutas que eludan controles. |

## Arquitectura

```mermaid
flowchart LR
    A[Aplicación] --> L[llm]
    A --> V[vector]
    A --> E[config y engine]
    E --> P[Provider de Bedrock]
    P --> B[aws/bedrock]
    LB[llm/bedrock] --> L
    LB --> B
    LO[llm/openai] --> L
    O[llm/otel] --> L
    B --> SDK[AWS SDK]
    PV[vector/pgvector] --> V
    S3[vector/s3] --> V
    S3 --> SV[aws/s3vectors]
    A --> M[Knowledge Bases, Guardrails y Agents]
    M --> SDK
```

```mermaid
flowchart TD
    C[YAML o inyección] --> B[Construir candidato]
    B --> V[Resolver capacidades y políticas]
    V -->|Inválido o desconocido obligatorio| X[Diagnóstico y conservar cliente válido]
    V -->|Válido| P[Publicar generación y drenar anterior]
    P --> F[Fijar generación y reservar presupuesto]
    F --> A[Seleccionar protocolo y verificar guardrails]
    A -->|Denegado| D[Detener]
    A -->|Autorizado| I[Invocar adaptador]
    I -->|Fallo recuperable antes de emitir| F
    I -->|Salida verificada| R[Consumidor]
    I -->|Fallo tras emitir| Q[Resultado parcial y cierre]
```

```mermaid
flowchart LR
    D[Documento] --> X[Extraer y segmentar]
    X --> I[Índice por generación de embeddings]
    Q[Consulta autenticada] --> ACL[Aplicar ámbito autorizado]
    ACL --> S[Recuperar y reordenar]
    I --> S
    S --> C[Contexto y fuentes autorizadas]
    C --> M[Modelo]
    M --> V[Verificar respaldo y citas]
    V --> A[Respuesta o abstención]
```

```mermaid
sequenceDiagram
    participant A as Aplicación
    participant M as Modelo
    participant J as Registro de acciones
    participant T as Herramienta
    A->>M: Turno con herramientas autorizables
    M-->>A: Solicitud con ID y argumentos
    A->>A: Validar, autorizar y obtener aprobación
    A->>J: Reservar identidad y argumentos
    A->>T: Ejecutar con clave idempotente
    T-->>A: Resultado o efecto incierto
    A->>J: Persistir o marcar conciliación
    A->>M: Entregar resultado correlacionado
```

## Catálogo de mejoras y borradores de ADR

| Mejora | Propuesta, alternativa y justificación | Impacto, compatibilidad y aceptación |
|---|---|---|
| G1 · Contratos de inferencia | Extender errores y suites por operación. Evaluar JSON nativo de Bedrock frente a herramientas forzadas. El JSON en texto libre introduce más fallos y repeticiones. | Alto / media. Mantener `ConverseJSONWithUsage` y estrategias aditivas. Revertir a la estrategia anterior en modelos compatibles. Cerrar con 3.1b, M2 y M5. |
| G2 · Capacidades | Resolver requisitos con evidencia y opcionalmente generaciones de cliente. Centralizar los matices en el borde evita ramas por modelo en el dominio. | Alto / media-alta. Integración opt-in para conservar construcción antigua. Probar M1–M4 y medir latencia fría y de caché. |
| G3 · Embeddings | Conservar `Embedder` y `Store`. Evaluar puerto adicional para lotes parciales, identidad del índice y migración. | Alto / media. Revertir el puntero de lectura preservando la generación previa. Cerrar con 3.3 y 3.4. |
| G4 · RAG autorizado | Usar ejemplo con recuperador autorizado, abstención y verificación de referencias. Extraer un paquete solo si los contratos convergen. | Alto / media. Mantener dependencias vectoriales independientes de LLM. Cerrar con recall y precisión de citas, incluido acceso revocado. |
| G5 · Herramientas | Helpers genéricos y ejemplo de registro de acciones, transacción y conciliación. Delegar el runtime general de agentes si se requiere. | Alto / alta cuando hay recuperación durable. Compatibilidad aditiva. Cerrar con interrupción después del efecto y deduplicación con conflicto explícito. |
| G6 · Medición y resiliencia | Extender `llm/otel`, reutilizar retry, rate limit y concurrencia, documentar presupuesto físico y lógico. Las tarifas permanecen externas. | Alto / media. Decoradores opt-in. Versionar cambios de convenciones y paneles. Cerrar con 3.15, 3.17 y 3.18. |
| G7 · MCP | Usar el SDK oficial. Mantener bridge opcional; ejemplo viable si solo hay un consumidor. | Condicionado / media. Sin dependencia nueva para consumidores LLM. Probar negociación, cambios, revocación y transporte. |
| G8 · Evaluación | Harness opcional, ejecución determinista en CI y evaluación real opt-in. Comparar repeticiones, jueces y expertos humanos. | Alto / media. Dependencias aisladas del runtime. Cerrar con 3.14 y datasets y rúbricas versionados. |

| ADR en discusión | Alternativas y decisión recomendada | Consecuencias |
|---|---|---|
| Puertos por capacidad | Mantener interfaces pequeñas y acceso nativo frente a una fachada que obliga a representar operaciones ausentes. | Binarios y dependencias por composición. Mayor necesidad de ejemplos y pruebas de contrato. |
| Validación antes de inferir | Combinar evidencia versionada, requisitos explícitos y metadatos frente a inferir capacidades por identificador o ensayar APIs con datos reales. | Menos llamadas incompatibles. Habrá que mantener vigencia, permisos y diagnósticos. |
| Efectos y guardrails | Separar autorización, validación, ejecución y conciliación. Mantener controles obligatorios en el fallback. | Las transacciones protegen filas propias. Efectos externos requieren idempotencia o consulta del destino. |
| Compatibilidad vectorial | Conservar coseno e igualdad y separar extensiones. Manejar generaciones de embeddings explícitamente. | Menor superficie portable. Aislamiento, modelo de metadatos y benchmarks quedan en el consumidor. |

### APIs actuales e hipotéticas

```go
// API actual.
result, err := llm.ConverseJSONWithUsage[Invoice](ctx, provider, req, opts)

// API hipotética. El caso de uso conserva llm.StructuredProvider.
provider, err := model.Open(ctx, cfg, model.Requirements{
    StructuredOutput: true,
})

// API hipotética. El ejecutor de la aplicación autoriza la operación.
lookup := tools.Define[CustomerQuery, Customer](
    "get_customer", customerQuerySchema, getCustomer,
)
```

Con el SDK nativo el consumidor construye el protocolo, esquema y configuración de salida, interpreta el motivo de finalización y valida el JSON. La API actual ya reduce ese trabajo. La API hipotética agrega validación previa al ensamblaje y puede devolver capacidades faltantes sin exponer tipos nativos. La definición genérica de herramienta evita reflexión en la ruta común y conserva autorización, aprobación y ejecución fuera del modelo.

### Alcance de módulos candidatos

| Módulo | Evaluación |
|---|---|
| `llm` | Extensiones aditivas de contratos, validación y errores comunes. |
| `llm/prompt` | Composición y ejemplos con stdlib. Extraer catálogo o validación solo si se comparte un contrato estable. |
| `llm/agent` | Runtime externo o aplicación; conservar `aws/bedrockagent` para agentes administrados. |
| `llm/tools` | Helper genérico pequeño condicionado a repetición demostrada. La aplicación ejecuta y autoriza. |
| `llm/mcp` | SDK oficial y puente opcional fuera de LLM. |
| `llm/memory` | Componer almacenamientos existentes. Retención, resumen y borrado son política del caso. |
| `llm/orchestrator` | Componer primitivas y ejemplos. Grafo durable fuera del núcleo recomendado. |
| `llm/rag` | Ejemplo, puertos propios del consumidor y extracción solo con contrato compartido de recuperación o citas. |
| `llm/evaluation` | Harness independiente, datasets y umbrales del producto. |
| `llm/cost` | Medición y reservas por composición, precios configurables y versionados. Evaluar un puerto transversal de presupuesto. |
| `llm/guardrails` | Evaluador pequeño y policy inyectada si convergen dos implementaciones. Reutilizar `aws/guardrails`. |
| `llm/cache` | Reutilizar `cache`; prompt caching nativo en adaptadores específicos. |
| `llm/anthropic` | Opt-in si un consumidor requiere capacidades nativas que no cubren Bedrock o el endpoint compatible. |
| `llm/gemini` | Opt-in si se requieren modalidades, autenticación o protocolo nativos. |
| `llm/azure` | Extensión en el borde para endpoint y credenciales o adaptador si diverge el protocolo. |
| `llm/ollama` | Configurar `llm/openai` para rutas compatibles. Cliente dedicado si se requieren operaciones propias. |
| `vector` | Conservar el contrato actual. Administración, híbrido y lotes como extensiones separadas. |

## Proveedores, almacenamiento y referentes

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

## Casos de referencia

| Caso | go-engine y evidencia observada | Aplicación y evidencia pendiente |
|---|---|---|
| Facturas | S3 versionado, SQS, Textract asíncrono, salida estructurada y durable. `invoice-intake` usa carga con checksum/MIME y persistencia con `ApplyOnceWithOptions`. | Taxonomía, montos, reglas, versión del prompt y calidad. Probar caída intermedia, redelivery y archivo exacto. |
| Asistente RAG | Embedder, vector, Knowledge Bases y [ejemplo RAG](../examples/rag). | Permisos, frescura, corpus, respaldo y abstención. Probar revocación y comparar contra búsqueda exacta. |
| Agente financiero | Turnos, herramientas, contexto, idempotencia, inbox/outbox y persistencia. | Identidad, aprobación, auditoría y conciliación de un efecto incierto. Probar pérdida de respuesta sin repetir pagos u otros efectos. |
| Enrutamiento de modelos | Puertos pequeños, retry, breaker, rate limit y decoradores. | Equivalencia por contrato, residencia, calidad y presupuesto. Comparar A/B con eval real. |
| Documentos distribuidos | S3, SQS, Textract, concurrency, DLQ y [ejemplo documental](../examples/document-ai). | Versionado de documentos, clasificación de fallos y reprocesamiento. Probar lote mixto y caída antes de ACK. |

## Calidad, rendimiento e impacto

- **Contratos y seguridad defensiva.** Compartir suites de fixtures para errores, roles, fragmentación, límites, cancelación y redacción. Usar fuzz para JSON, fragmentos, parsing y validación de límites. Las pruebas con servicios de pago deben ser opt-in y registrar ambiente y modelo.
- **Evidencia por entorno.** Fixtures acreditan protocolo y flujos deterministas. El emulador acredita operaciones de infraestructura que efectivamente soporte. Ollama con pgvector acredita inferencia y recuperación locales para una configuración. AWS real acredita IAM, perfiles y características habilitadas en la región comprobada.
- **Límite físico de llamadas.** Hasta `N × R × S` para `N` candidatos, `R` intentos del wrapper y `S` intentos del SDK por intento, con una llamada lógica nativa por operación y antes de cortes por plazo. En Bedrock embeddings se añade el número de elementos reenviados. Usar un contador de servidor, reloj controlado y pruebas de permiso liberado durante el backoff.
- **Líneas base pendientes.** Comparar SDK y adaptador con modelo, región, payload y carga idénticos. Medir p50/p95, primer fragmento, asignaciones, memoria y goroutines tras cancelar. Medir requests físicos, throughput y reenvíos en embeddings. En RAG comparar con búsqueda exacta sobre corpus etiquetado y distintos niveles de selectividad, y medir recall@k, precisión de citas y abstención. Un escenario de aislamiento exige cero fugas.
- **Calidad de evaluación.** Usar un corpus reservado y fijar modelo, prompt, esquema, muestra y configuración. Reportar repeticiones, dispersión y desacuerdos entre jueces. Sustentar los umbrales con la línea base y el costo de error del caso de uso.
- **Impacto de dependencias.** Medir tamaño de binario y grafo en consumidores limpios con `GOWORK=off`, con y sin decoradores y adaptadores agregados. Conservar interfaces existentes y documentar la reversión por configuración o generación de cliente/índice. Calificar comportamiento, no solo compilación, antes de anunciar portabilidad.

## Preguntas abiertas

1. ¿Qué casos de uso deben cambiar de modelo solo con un identificador y cuáles pueden declarar una estrategia de operación explícita?
2. ¿Quién mantiene la evidencia de capacidades y con qué vigencia, permisos y cobertura regional?
3. ¿En qué productos se requiere reserva de cuota distribuida o conciliación financiera real?
4. ¿Qué consumidores comparten un contrato suficientemente parecido para MCP, recuperación custom o ejecución tipada de herramientas?
5. ¿Qué sistemas destino permiten consulta de conciliación o clave idempotente para sus efectos externos?
6. ¿Cuántos proveedores y almacenes puede sostener el equipo con consumidores identificados y suites de contrato mantenidas?
