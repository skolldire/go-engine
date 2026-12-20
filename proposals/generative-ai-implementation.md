# IA generativa en go-engine · seguimiento de implementación

Numeración reconstruida sobre 2aa79f61 a partir del [diagnóstico](generative-ai-technical-analysis.md) y el [refinamiento](generative-ai-technical-refinement.md). La numeración original de la conversación no está en esos archivos. Los primeros 30 puntos siguen las filas funcionales comunes, los siguientes 14 conservan M y G y los últimos cuatro son controles transversales. Las filas se solapan y no representan 48 funciones nuevas ni un orden de ejecución.

**Biblioteca** identifica un contrato o implementación disponible. **Ejemplo** indica una composición de referencia con límites explícitos. **Parcial** identifica una garantía aún incompleta. **Delegado** deja la decisión o integración en el consumidor por diseño. **Control** identifica una comprobación repetible. Las rutas son relativas a la raíz.

| ID | Referencia | Estado | Evidencia y límite |
|---|---|---|---|
| AI-01 | 3.1a | Biblioteca | ChatProvider y TurnProvider en llm. CheckChat contrasta chat, fragmentos, cancelación y retorno temprano. |
| AI-02 | 3.1b | Biblioteca | ConverseJSONWithUsage valida localmente. IsCorrectableResponse impide confundir truncamiento y filtrado con JSON corregible. La aplicación autoriza cualquier repetición. |
| AI-03 | 3.1c | Biblioteca | aws/bedrock.StartAsync, GetAsync y WaitAsync conservan un ARN reanudable. El plazo limita la espera local. El consumidor persiste token y ARN, configura S3 y valida el formato nativo. |
| AI-04 | 3.2a | Ejemplo | TestInputBoundary separa roles, rechaza variables faltantes y mantiene el texto sin interpolación. |
| AI-05 | 3.2b | Delegado | Prompt Management y tokenización dependen del destino. Utilizar su SDK cuando haya un consumidor concreto. |
| AI-06 | 3.3a | Biblioteca | EmbedIndividually conserva índices y errores, sin reenvío interno. CheckEmbeddings valida el lote normal en dos adaptadores. |
| AI-07 | 3.3b | Biblioteca | vector.WithNamespace aísla claves, consultas y borrados por generación. La aplicación define el espacio, verifica cobertura, replica bajas y conmuta lectura y encoder. |
| AI-08 | 3.4a | Biblioteca | vector.Store mantiene coseno y filtros de igualdad con pgvector y S3. Métricas e índices especializados quedan fuera del puerto. |
| AI-09 | 3.4b | Ejemplo | TestEvidenceScope comprueba filtro por tenant, colección y generación antes de ordenar. ACL complejas requieren una partición autorizada o consulta específica. |
| AI-10 | 3.5a | Ejemplo | TestBedrockModelRouting distingue InvokeModel de Converse. aws/knowledgebase sigue siendo una alternativa administrada. |
| AI-11 | 3.5b | Ejemplo | TestRevokedDuringGeneration descarta citas revocadas o inventadas. Una cita permitida puede ser irrelevante. |
| AI-12 | 3.6a | Biblioteca | aws/bedrockagent conserva sesión y retorno de control. AgentCore requiere su propia integración. |
| AI-13 | 3.6b | Delegado | Estado durable y planificación del agente pertenecen a la aplicación. El ejemplo de acciones cubre una sola intención. |
| AI-14 | 3.7a | Biblioteca | DecodeToolArguments reutiliza ValidateToolCalls y decodificación estricta. Validar el turno completo antes de ejecutar. |
| AI-15 | 3.7b | Ejemplo | TestReconcileAction comprueba aprobación, conflicto y consulta tras perder confirmación. Persistencia real a cargo del consumidor. |
| AI-16 | 3.8 | Delegado | MCP mediante SDK externo. No se añade dependencia a llm. Reconexión y revocación dependen del cliente seleccionado. |
| AI-17 | 3.9 | Delegado | Historial, TTL, borrado y resúmenes requieren reglas del producto sobre persistencia existente. |
| AI-18 | 3.10 | Ejemplo | routing.go mantiene plazo y presupuesto de llamadas entre destinos. Grafos durables se delegan. |
| AI-19 | 3.11 | Ejemplo | TestFallbackBoundary bloquea controles no disponibles. El consumidor integra aws/guardrails y define la política. |
| AI-20 | 3.12a | Ejemplo | TestInputBoundary comprueba tamaño, firma PDF y rechazo de URI. No garantiza seguridad ni validez interna del archivo. |
| AI-21 | 3.12b | Biblioteca | aws/textract y aws/transcribe mantienen contratos propios de trabajo y resultado. |
| AI-22 | 3.13 | Biblioteca | TestStreamRetryBoundary evita repetir StreamText tras el callback dentro de la misma llamada. El consumidor controla reinicios externos. |
| AI-23 | 3.14 | Delegado | TestPairedEvaluation demuestra la comparación. Corpus reservado, exactitud por campo, rúbrica humana y umbrales requieren datos del consumidor. CheckStructured califica el contrato independientemente de la calidad. |
| AI-24 | 3.15 | Ejemplo | TestSharedBudget reserva límites concurrentes locales y mantiene uso desconocido retenido. Las tarifas y conciliación distribuidas son externas. |
| AI-25 | 3.16 | Delegado | cache.GetOrLoad se compone con claves que incluyan ámbito, permisos, versiones y esquema. No se cachean respuestas implícitamente. |
| AI-26 | 3.17 | Biblioteca | llm/otel.Decorator.Chat registra primer fragmento y uso informado, sin texto. El transporte mide envíos físicos. |
| AI-27 | 3.18 | Biblioteca | retry.WithRetryAfter y resilience siguen optativos. TestPhysicalAttempts valida la sesión predeterminada. |
| AI-28 | 3.19 | Biblioteca | Contratos por operación y pruebas locales OpenAI compatible y Bedrock. Sin inferir paridad para otros endpoints. |
| AI-29 | 3.20 | Ejemplo | examples/assembled-app/support_llm_test.go compara config/viper, engine y constructor directo. |
| AI-30 | 3.21 | Parcial | llmtest.CheckStructured verifica validación y cancelación con fixtures OpenAI y Bedrock. TestSupportModelConfiguration capta el ID solicitado por YAML e inyección. Permisos, modelo físico y equivalencia de calidad requieren verificación en destino. |
| AI-31 | M1 | Ejemplo | routing.go acepta evidencia vigente por destino y protocolo. Ausencia o contradicción bloquea la operación. No consulta un catálogo remoto. |
| AI-32 | M2 | Biblioteca | GenerationOptions conserva presencia. TestChatAndStreaming captura temperatura cero. ChatRequest.MaxTokens conserva el cero histórico como predeterminado. |
| AI-33 | M3 | Ejemplo | Publicación y admisión comprueban configuración y autorización. Desconocer permisos reales sigue requiriendo validación externa. |
| AI-34 | M4 | Ejemplo | TestGenerationAffinity cubre A activo, B nuevo, C inválido y reversión. Transportes compartidos, sin recursos propios por generación. |
| AI-35 | M5 | Biblioteca | llm/bedrock.NewWithJSONSchema selecciona Converse con formato nativo antes de enviar. New mantiene herramienta forzada. TestNativeSchema comprueba filtrado, truncamiento, validación y ausencia de fallback implícito. Nuevos codecs requieren evidencia. |
| AI-36 | M6 | Ejemplo | TestFallbackBoundary permite throttling sin espera solo antes de emitir. No reenvía 503 ambiguo ni ignora Retry-After. |
| AI-37 | G1 | Biblioteca | TestStructuredTerminalFailure verifica una petición sin resultado utilizable ante filtro o truncamiento. |
| AI-38 | G2 | Ejemplo | Validación local optativa fuera del motor. No se amplían las interfaces del consumidor. |
| AI-39 | G3 | Biblioteca | Embed mantiene lotes originales. TestIndependentEmbeddings repite únicamente la posición fallida bajo decisión explícita. |
| AI-40 | G4 | Ejemplo | El recuperador en examples/rag evita enviar contexto cuando no queda evidencia y revalida al aceptar. |
| AI-41 | G5 | Ejemplo | actions.go separa aprobación, intención, efecto, confirmación y consulta sin runtime de agentes. |
| AI-42 | G6 | Biblioteca | llm/otel.Decorator.WithTokenUsage mide cantidades positivas informadas por operación. TestTokenMetrics comprueba ausencia de doble conteo y uso desconocido. Precios, conciliación y reservas distribuidas pertenecen al producto. |
| AI-43 | G7 | Delegado | Mantener MCP fuera del grafo básico hasta disponer de consumidores y una prueba real de interoperabilidad. |
| AI-44 | G8 | Ejemplo | evaluation_test.go separa calidad estadística del contrato y no enlaza un evaluador al runtime. |
| AI-45 | Compatibilidad | Control | check-module quick y ejecución independiente del consumidor con GOWORK=off y módulos locales. No demuestra una publicación. |
| AI-46 | Dependencias | Control | modules.sh, check-module-versions, lint-arch y lint-deps. Sin módulos o SDK adicionales. |
| AI-47 | Reintentos | Control | aws/core sin cambios. TestPhysicalAttempts cuenta 429 y 503 para cinco rutas. No cubre proxies externos o redelivery. |
| AI-48 | Calificación | Control | Race, lint, AWS Emulator y fixtures separados. Inferencia real, IAM, calidad y costos quedan fuera de la evidencia local. |

## Reproducción y límites

- [Consumidor independiente](../examples/standalone/llm/composed/README.md) contiene los ejemplos de políticas, evaluación y recuperación.
- [RAG](../examples/rag/README.md) explica aislamiento, migración y cómo probar Ollama con pgvector.
- [Bedrock](../llm/bedrock/README.md) distingue el middleware de sesión del cliente nativo en turnos.
- [LLM](../llm/README.md) describe la clasificación de errores y resultados incrementales.

Para revertir una composición se vuelve al constructor y a los puertos existentes. Un índice previo solamente puede restaurarse junto con su encoder y después de aplicar revocaciones y bajas pendientes. El retiro de un ejemplo no permite omitir controles obligatorios de acceso ni repetir acciones inciertas.

## Revisión de correcciones y evidencia local

El inventario anterior conserva la lectura histórica. Esta sección actualiza sus conclusiones. Rama `feature/improve-for-generative-AI-2`, HEAD `44af01cfaa0508cd702aab5af0c4ab9e004c62dc`, árbol inicial limpio. Tanto HEAD como `72528b7a` apuntaban al árbol `e8a00ee41536dcf8fe65e7beaae26fb07f38244f`. Resultados del 20 de diciembre de 2026 sobre la copia modificada, Go 1.27.5 darwin/arm64, Apple M1 Max. Docker se utilizó para las dos integraciones locales.

### Defectos reproducidos y corregidos

| ID | Garantía | Capa | Validación | Evidencia y límite |
|---|---|---|---|---|
| C1 | Clasificación estructurada | biblioteca | verificado | [TestStructuredTerminalFailure](../llm/bedrock/bedrock_test.go) fallaba con respuesta inválida corregible. [Converse](../llm/bedrock/bedrock.go) descartaba el motivo en el camino de herramientas. Ahora delega en ConverseStructured antes de descartar el resumen. |
| C2 | Espera preservada | biblioteca | verificado | [TestPhysicalAttempts](../llm/bedrock/chat_test.go) observó cero en cinco rutas con 429 y tres segundos. [conversationError](../llm/bedrock/chat.go) ahora inspecciona la respuesta Smithy envuelta y conserva ambas clases de throttling. |
| C2 | Decisión de cambio | composición | verificado | [TestThrottleFallback](../llm/bedrock/validated_test.go) cuenta A y B en HTTP local. A recibe una petición. B recibe cero con espera, cabecera ausente, inválida o efecto pendiente. Con cero explícito autorizado recibe una. |

C1 cubre HTTP 200 con contenido vacío o JSON aparente, ambas estrategias, los dos métodos y los dos helpers genéricos. Se exige una petición por operación, cero valor utilizable y uso preservado donde existe resumen. Los dos motivos de longitud se reconocen con ErrTruncated, los dos filtros con ErrFiltered y la señal explícita simulada refusal con ErrRefused. No se infiere rechazo a partir del texto. Un error de formato sin causa terminal conserva ErrInvalidResponse. Comprobar IsCorrectableResponse antes de considerar una corrección autorizada. La clasificación por sí sola nunca reenvía.

C2 usa [un parser compartido](../llm/retryafter/header.go) con reloj inyectable. Segundos positivos y fechas futuras informan espera. Desbordamiento satura la duración. Duplicados, ausencia y sintaxis inválida bloquean el cambio inmediato. OpenAI admite milisegundos en ausencia de la cabecera estándar. El [selector](../llm/routing/stream.go) exige contexto con plazo, IDs únicos y admisión por destino. Una fecha vencida o cero explícito permiten evaluar la alternativa antes de emitir. La aplicación comprueba autorización, residencia, presupuesto compartido y acciones pendientes. Una denegación, 503 ambiguo, cancelación o salida visible corta la cadena. El límite cuenta invocaciones del adaptador. Un middleware que reintenta necesita su propio contador de transporte y el mismo plazo. Se conservó aws/core sin cambios.

### Portabilidad por operación

**Sí para destinos ya compatibles y configurados.** El costo inicial del modo validado consiste en construir una vez con [NewValidated](../llm/bedrock/validated.go), requisitos de la aplicación y un catálogo confiable. La selección histórica explícita sigue disponible. En el fixture la región es us-east-1 y A/B son IDs solicitados, sin perfil real. Las rutas HTTP prueban el ID enviado. El modelo físico y los permisos efectivos siguen sin verificar.

| Operación | Cambio A → B | Ruta y límite | Evidencia local |
|---|---|---|---|
| Texto | Solo identificador | Converse, system y temperatura cero conservados | TestPortableOperations |
| Historial | Solo identificador si se confirma history | Roles y límites compatibles, verificar historial real por pareja | Validación local, cambio multivuelta pendiente |
| Streaming de texto | Solo identificador | ConverseStream, sin reenvío tras publicar | TestPortableOperations y TestInvoiceReload |
| JSON tipado | Solo identificador después de adoptar selección validada | Converse con herramienta forzada A o esquema nativo B. Mantener validación de esquema y negocio | TestInvoiceReload |
| Herramientas | Solo identificador para turnos nuevos compatibles | Converse y tools. Con acciones pendientes conservar cliente e IDs | TestPortableOperations, continuidad entre sesiones pendiente |
| Streaming de herramientas | Solo identificador para protocolo compatible | ConverseStream, esperar argumentos completos | TestPortableOperations y TestToolTurnAndStream |
| PNG y PDF de entrada | Solo identificador con MIME habilitado | Partes inline de turnos, sin descargar referencias arbitrarias | Captura de solicitudes sintéticas |
| Otros formatos nativos o streaming nativo | Adaptador necesario | Sin codec verificado no se intenta InvokeModelWithResponseStream | TestClosedAdmission |
| Embedding individual o lote | Incompatible para un espacio diferente | InvokeModel Titan V2 por elemento. Otro formato exige adaptador y otra generación de índice | TestEmbeddingsBatch y TestIndependentEmbeddings |
| Otra región o perfil con restricciones distintas | Configuración adicional | Sesión, permisos, catálogo y residencia por validar | Sin ejecutar en AWS |

El [ejemplo ejecutable](../examples/assembled-app/model_reload_test.go) usa la misma función classifyInvoice por inyección y mediante engine.Load, provider.Open y una sesión compartida. La instancia invoices conserva max_tokens 1024.

```diff
-        model_id: A
+        model_id: B
```

La configuración directa parte de native.Config. El ejemplo con motor decodifica la instancia YAML sobre sus valores predeterminados. Son caminos alternativos. Las opciones por operación se validan contra el catálogo y nunca amplían las garantías. ChatRequest.MaxTokens cero hereda el límite y un puntero a cero en GenerationOptions se rechaza. Top-p carece de traducción en estos contratos. El catálogo versionado admite nuevas entradas del protocolo existente sin recompilar. Quien aporta metadatos debe verificar su procedencia, versión, región, vigencia y alcance. No se consulta automáticamente una cuenta del proveedor.

Cambiar un archivo por sí solo deja intactas las referencias inyectadas. Por defecto se reconstruye al reiniciar con el mismo binario. El ejemplo relee YAML y JSON por señal explícita, serializa recargas y publica el candidato válido atómicamente. Un stream retiene A, tres recargas concurrentes activan B, C falla sin sustituir B y se revierte a A. No hay observador automático. Comparar la generación activa de cada réplica contra la deseada. Si existen herramientas pendientes, conservar la referencia hasta conciliarlas. Antes de cerrar transportes propios esperar el drenaje de sus operaciones. El ejemplo comparte transporte y no acredita el cierre de uno privado.

### Validación por identificador

Cada fila remite a la garantía y evidencia de la tabla inicial. Las precisiones siguientes prevalecen cuando cambia la implementación. Verificado se limita al caso local indicado.

| ID | Capa | Estado | Prueba, alcance y acción pendiente |
|---|---|---|---|
| AI-01 | biblioteca | verificado | CheckChat y TestPortableOperations con transporte local. |
| AI-02 | biblioteca | verificado | C1 y TestNativeSchema. Validar contenido en el consumidor. |
| AI-03 | biblioteca | verificado | TestResumeAfterLocalDeadline y TestAsyncLostReceipt. El fixture reconoce el mismo token tras perder la respuesta. Cancelar la espera deja activo el trabajo remoto. |
| AI-04 | ejemplo | verificado | TestInputBoundary, variables y roles separados. |
| AI-05 | aplicación | no aplicable con justificación | Catálogo de prompts y tokenizador dependen del destino elegido. |
| AI-06 | biblioteca | verificado | TestIndependentEmbeddings comprueba orden, cancelación y repetición selectiva. |
| AI-07 | biblioteca | verificado | TestNamespaces. Versionar modelo, dimensión, normalización y procesamiento. |
| AI-08 | biblioteca | parcial | Contrato local. Validar recuperación sobre pgvector con datos autorizados. |
| AI-09 | ejemplo | verificado | TestEvidenceScope comprueba el alcance previo a la selección. |
| AI-10 | ejemplo | parcial | TestBedrockModelRouting y fuentes del emulador. Falta inferencia local con índice real. |
| AI-11 | ejemplo | verificado | TestInventedCitation y TestRevokedDuringGeneration. Retener la respuesta hasta la última autorización. |
| AI-12 | biblioteca | parcial | Pruebas locales de bedrockagent. Falta agente administrado real. |
| AI-13 | aplicación | no aplicable con justificación | Decisiones de planificación y persistencia duradera pertenecen al flujo de negocio. |
| AI-14 | biblioteca | verificado | TestDecodeToolArguments rechaza IDs duplicados y argumentos inválidos. |
| AI-15 | ejemplo | verificado | TestReconcileAction. La aplicación debe persistir la intención y conciliar con el destino. |
| AI-16 | control | verificado | Sin SDK MCP en dependencias de pruebas LLM. Interoperabilidad sin ejecutar. |
| AI-17 | aplicación | no aplicable con justificación | Retención y eliminación física de historiales dependen del almacén. |
| AI-18 | composición | verificado | TestFallbackEvidence y TestAdmissionBoundary cubren ambigüedad, cancelación, duplicados, denegación, callback y fecha vencida. |
| AI-19 | ejemplo | parcial | TestFallbackBoundary bloquea al fallar autorización. Faltan políticas reales de la cuenta. |
| AI-20 | ejemplo | verificado | TestInputBoundary y TestPortableOperations. La firma de archivo no sustituye la validación integral del formato. |
| AI-21 | biblioteca | sin ejecutar | Transcripción de staging y extracción real requieren autorización. |
| AI-22 | biblioteca | verificado | TestStreamRetryBoundary y TestSlowReaderCancellation comprueban límite de reenvío y desconexión del transporte. |
| AI-23 | ejemplo | verificado | TestPairedEvaluation produce cuatro JSON válidos y tres aciertos en B. |
| AI-24 | ejemplo | verificado | TestSharedBudget bajo race. Cuotas de varias réplicas requieren coordinación externa. |
| AI-25 | ejemplo | parcial | [TestDerivedScope](../examples/standalone/cache/composed/derived_test.go) aísla ocho dimensiones, simula expiración y generaciones. El almacén de prueba carece de borrado físico. |
| AI-26 | biblioteca | verificado | TestChatTelemetry y TestUsageAcrossDestinations. Omite contenido y no fabrica tokens. |
| AI-27 | biblioteca | verificado | C2 y estrés de retry y resilience. El dueño de cada operación decide si repetir. |
| AI-28 | biblioteca | parcial | CheckStructuredFailure compartido. Faltan proveedores y modelos reales. |
| AI-29 | ejemplo | verificado | TestInvoiceReload por inyección y YAML en un solo binario. |
| AI-30 | composición | parcial | Matriz anterior. Contrato local por operación, calidad y permisos pendientes. |
| AI-31 | biblioteca | verificado | M1 TestClosedAdmission. Catálogo suministrado, sin sondeo remoto. |
| AI-32 | biblioteca | verificado | M2 TestPortableOperations y TestClosedAdmission. Cero de temperatura y exceso de límite. |
| AI-33 | composición | verificado | M3 TestExternalConsumer y TestInvoiceReload. Diagnóstico local de instancia, sin consultar IAM. |
| AI-34 | ejemplo | parcial | M4 TestInvoiceReload. Falta probar transportes privados, sesiones de herramientas y convergencia distribuida. |
| AI-35 | biblioteca | verificado | M5 NewValidated elige el codec antes del envío. No cubre protocolos sin implementar. |
| AI-36 | composición | verificado | M6 C2 en stream de texto. Las cadenas con causas múltiples bloquean B. Autorización explícita por intento. |
| AI-37 | biblioteca | verificado | G1 C1 y C2. Un fallo terminal no autoriza corrección. |
| AI-38 | composición | verificado | G2 [TestExternalConsumer](../examples/standalone/llm/bedrock/composed/validated_test.go) ejecuta ambos constructores sin motor. |
| AI-39 | biblioteca | verificado | G3 AI-06 y AI-07. Mantener encoder previo, reproducir bajas y comparar cobertura antes de cambiar lectura. |
| AI-40 | ejemplo | verificado | G4 AI-09 y AI-11. La revocación no retira fragmentos ya enviados. |
| AI-41 | ejemplo | verificado | G5 AI-14 y AI-15. Si no existe consulta ni idempotencia, detener y conciliar manualmente. |
| AI-42 | composición | parcial | G6 A sin uso y B con uso parcial. Falta una traza integrada con reintentos externos, transporte y facturación. |
| AI-43 | aplicación | no aplicable con justificación | G7 Sin integración MCP. Al reconectar renegociar, renovar lista y esquemas, invalidar permisos y comprobar denegaciones. |
| AI-44 | ejemplo | parcial | G8 AI-23. Pendientes corpus reservado real, rúbrica, repeticiones y desacuerdos humanos. |
| AI-45 | control | verificado | Ocho consumidores sin replace con proxy temporal y GOWORK=off. Falta publicación pública. |
| AI-46 | control | verificado | Catálogo, límites, versiones y dependencias. Se alinearon 15 go.mod con las cuatro versiones candidatas. |
| AI-47 | control | verificado | TestPhysicalAttempts, una invocación HTTP por operación para 429 y 503 en el fixture sin middleware adicional. |
| AI-48 | control | parcial | Evidencia local descrita abajo. Quedan integraciones externas. |

### Ejecución reproducible

```sh
go version
git status --short
git rev-parse HEAD
git rev-parse HEAD^{tree} 72528b7a^{tree}
./scripts/modules.sh validate
./scripts/modules.sh lint-lists
./scripts/check-module-versions.sh
make lint-arch
make lint-deps
make lint-docs
go test -race -count=1 -mod=readonly -json ./llm/... ./llm/bedrock/... ./llm/openai/... ./llm/otel/... ./aws/core/... ./aws/bedrock/... ./aws/bedrockagent/... ./aws/guardrails/... ./aws/knowledgebase/... ./engine/providers/aws/bedrock/... ./vector/... ./vector/pgvector/... ./vector/s3/... ./examples/rag/... ./examples/assembled-app/... ./examples/document-ai/... ./retry/... ./resilience/...
RETRY_STRESS=1 RESILIENCE_STRESS=1 go test -race -count=1 -run '^TestStress' -json ./retry/... ./resilience/...
(cd examples/standalone/llm/composed && GOWORK=off go test -race -count=1 -mod=readonly -json ./...)
(cd examples/standalone/llm/bedrock/composed && GOWORK=off go test -race -count=1 -mod=readonly -json ./...)
(cd examples/standalone/cache/composed && GOWORK=off go test -race -count=1 -mod=readonly ./...)
go list -deps -test ./llm/... ./llm/bedrock/... ./llm/openai/... ./llm/otel/...
go test -race -c -o "$D/invoices.test" ./examples/assembled-app
"$D/invoices.test" -test.run '^TestInvoiceReload$' -test.v
make aws-emulator-test
make example-e2e
git diff HEAD --check
```

D fue un directorio temporal fuera del repositorio. Para example-e2e se limitó la compilación del contenedor con GOFLAGS=-p=2 mediante un wrapper local de docker create. No se cambió el workflow. Los comandos con AWS Emulator y E2E se ejecutaron por separado de las pruebas locales.

| Suite | Paquetes con pruebas aprobados | Principales aprobadas | Subpruebas aprobadas | Fallidas | Omitidas principales |
|---|---:|---:|---:|---:|---:|
| Selección inicial | 20 | 105 | 85 | 0 | 16 |
| Selección final con race | 22 | 118 | 119 | 0 | 16 |
| Consumidor llm inicial | 1 | 6 | 7 | 0 | 0 |
| Consumidor llm final | 1 | 6 | 8 | 0 | 0 |
| Consumidor Bedrock | 1 | 1 | 0 | 0 | 0 |
| Estrés opcional | 2 | 4 | 0 | 0 | 0 |
| AWS Emulator, última ejecución | 23 | 159 | 94 | 0 | 2 |
| Ejemplo ensamblado E2E | 1 | 14 | 28 | 0 | 1 |

Se cuentan eventos de Go por separado, incluidos ejemplos y semillas de fuzz. Los paquetes sin pruebas quedan fuera. El antecedente de 203 aprobaciones coincide aritméticamente con 105 + 85 + 6 + 7, pero no se pudo reconstruir su omisión adicional. Las suites se solapan. El consumidor de caché también pasó. Los tres ejemplos independientes usan reemplazos locales. Las omisiones de la selección fueron nueve dependencias del emulador o de Redis, dos de Ollama, cuatro de estrés y una de staging. Las integraciones adicionales cubrieron los servicios compatibles, incluida la reentrega tras persistir antes del ACK. La DLQ se verificó en la suite SQS separada. No se demostró un único flujo documental hasta la DLQ.

Controles ejecutados con éxito para llm, llm/bedrock, llm/openai, llm/otel y aws/bedrock mediante `make check-module M=$m MODE=quick` y `make check-module M=$m MODE=consumers`. Lint desde cada módulo con `GOWORK=off golangci-lint run --config "$OLDPWD/.golangci.yml" --timeout=10m ./...` para esos cinco, examples/rag, examples/assembled-app y los tres consumidores. Se corrigieron el agrupamiento de imports de un ejemplo y una comparación duplicada detectados por lint. La calificación se limita a la selección indicada.

### Rendimiento local y límites de aprobación

Se ejecutó `go test -run '^$' -bench BenchmarkLocal -benchmem -benchtime=150x -cpu=2 -count=3 ./llm/bedrock` con la misma prueba sobre una copia de referencia y la copia modificada. Medianas de tres medias por corrida, 150 operaciones secuenciales por corrida, HTTP local con una respuesta fija. La dispersión del stream actual fue de 138 a 236 µs por operación. No hay evidencia suficiente para fijar un umbral de regresión.

| Métrica | Referencia | Copia de trabajo |
|---|---:|---:|
| Construcción ns/op | 1179 | 1326 |
| Construcción B/op y asignaciones | 2532 y 25 | 2540 y 25 |
| Stream ns/op | 210791 | 214569 |
| Primer fragmento ns/op | 204866 | 207569 |
| Stream B/op y asignaciones | 56446 y 759 | 56467 y 759 |
| Solicitudes por stream | 1 | 1 |

`go test -run '^$' -bench InvoiceReload -benchmem -benchtime=150x -cpu=2 -count=3 ./examples/assembled-app` dio 94621 ns/op, 37967 B/op y 481 asignaciones para releer archivos, construir y publicar. No existe referencia de recarga equivalente. La prueba de cancelación observa el cierre del transporte. Faltan perfiles de retención y recuento de goroutines en carga sostenida.

El emulador no sirve embeddings Titan. Ollama y pgvector no estaban configurados. Para probarlos usar [las instrucciones locales](../examples/rag/README.md) con RAG_POSTGRES_DSN y GO_ENGINE_TEST_OLLAMA_URL. El E2E omite intencionalmente Transcribe real. Solo en staging autorizado, definir GO_ENGINE_TEST_AWS_REGION y GO_ENGINE_TEST_TRANSCRIBE_INPUT_BUCKET y GO_ENGINE_TEST_TRANSCRIBE_OUTPUT_BUCKET, y ejecutar `GO_ENGINE_TEST_AWS_TRANSCRIBE=1 go test -count=1 -run '^TestAWSStagingTranscription$' ./examples/assembled-app`. Esperar la transcripción del WAV de prueba.

Para aprobar una pareja real, suministrar sesión autorizada, región, perfiles A/B y evidencia revisada al mismo clasificador. El fixture local fija su endpoint y no sirve como prueba remota. Falta un harness de staging para verificar permisos, estrategia, residencia, consumo e identidad efectiva cuando el proveedor la informe. Comparar por campo y por clase en un corpus reservado, con repeticiones y rúbrica humana. Ninguna cuenta de pago fue utilizada. Las referencias internas ya apuntan a la candidata que incluye retryafter. Repetir la verificación desde el proxy oficial después de publicar. Para revertir, restaurar juntos los módulos compatibles y conservar la configuración anterior y sus restricciones de seguridad.

### Revisión de fallback y versiones candidatas

Antes de la corrección, [TestFallbackEvidence](../llm/routing/stream_test.go) reprodujo cinco envíos indebidos a B. El selector recorre los envoltorios y exige una única cadena con un solo ThrottleError. Distingue la causa de su propio marcador ErrThrottled. Rechaza cualquier bifurcación ambigua, indicaciones anidadas y entradas inválidas, aunque una espera individual admita el cambio. El error bloqueado se devuelve intacto.

| Control | Capa | Estado | Resultado local |
|---|---|---|---|
| AI-18, AI-36, C2 | biblioteca | verificado | 13 casos nuevos. A recibió una invocación por caso. Solo el cero y la fecha vencida inequívocos generaron una llamada autorizada a B. TestAdmissionBoundary también comprueba cancelación del contexto al admitir B. |
| AI-45 | control | verificado | apidiff -incompatible contra el árbol inicial sin diferencias incompatibles en llm, llm/llmtest, llm/bedrock, llm/openai y llm/otel. |
| AI-46 | control | verificado | Plan en seco de la familia mediante scripts/release-plan.sh --track independent. Publicar llm/v0.4.0 antes de llm/openai/v0.2.4, llm/bedrock/v0.4.0 y llm/otel/v0.2.1. Estos tres dependen de llm y son independientes entre sí. |
| AI-48 | control | verificado | go test -count=1 ./llm/... y go test -race -count=20 ./llm/routing. La selección multimódulo actualizada se muestra arriba. Los resultados de Docker son de la revisión anterior a este ajuste. |

Se empaquetaron los cuatro módulos candidatos por separado, excluyendo módulos anidados, y las etiquetas existentes de aws/core y aws/bedrock en un proxy temporal file://. Se copiaron los consumidores minimal y composed de los cuatro módulos a directorios temporales, sin directivas replace. Con GOWORK=off, una caché de módulos inicialmente vacía y la caché de descargas como segunda fuente se ejecutaron go mod tidy, go test -race -count=1 -mod=readonly ./... y go mod verify. Los ocho compilaron, dos ejecutaron pruebas y seis solo comprobaron compilación. Se excluyó la ruta interna de la consulta a la base pública de checksums para ensayar versiones aún sin publicar. Esta prueba demuestra resolución local de los artefactos candidatos. La disponibilidad y sumas públicas siguen pendientes.

### Revisión de Inspect en ramas hermanas

Antes de la corrección, Inspect localizaba el primer marcador con errors.As y buscaba otro solo dentro de su causa. Con un reloj fijo, Inspect(errors.Join(zero, pending)) devolvió Immediate e Inspect(errors.Join(pending, zero)) devolvió Pending. Ahora [Inspect](../llm/retryafter/header.go) recorre el árbol con una pila explícita por ambas firmas de Unwrap, cuenta apariciones del marcador privado y devuelve Invalid en la segunda. Un ThrottleError con ErrThrottled y su causa sigue contando como una sola indicación. [TestInspectTree](../llm/retryafter/header_test.go) comprueba ambos órdenes en cuatro formas de árbol y conserva causa, sentinela y duración. El selector ya bloqueaba estas entradas. Inspect describe la espera y la autorización sigue en routing.Stream.

| Control | Capa | Estado | Resultado local |
|---|---|---|---|
| AI-18, AI-36, C2, M6 | biblioteca | verificado | La regresión falla con el algoritmo anterior (zero y pending) y pasa con el índice. go test -race -count=20 -mod=readonly ./llm/retryafter ./llm/routing aprobado. |
| AI-48 | control | verificado | Selección multimódulo con -race: 254 pruebas y subpruebas aprobadas, 16 omitidas y 22 paquetes aprobados. Las omisiones requieren AWS Emulator, Redis, Ollama, Postgres, staging AWS o RETRY_STRESS y RESILIENCE_STRESS. La diferencia frente a la referencia histórica de 237 incluye las subpruebas de TestInspectTree y TestFallbackEvidence. No se reconstruyó el conteo anterior. Los consumidores standalone llm/composed, llm/bedrock/composed y cache/composed aprobaron con GOWORK=off. |
| AI-45, AI-46 | control | parcial | modules.sh validate, lint-lists y check-module-versions aprobados con GOPATH distinto de GOROOT. lint-arch se detiene por falta de caché offline en database, azure/core y proveedores SQL, ajenos a este cambio. |
| Rendimiento | biblioteca | indicativo | BenchmarkInspect con cinco repeticiones en un equipo con carga: single 94–209 ns y 3 asignaciones antes, 113–149 ns y 1 asignación después. joined 48–61 ns y wrapped 35–38 ns después, frente a 107–372 ns antes. Sin benchstat, sin medición sostenida de memoria ni goroutines. |
