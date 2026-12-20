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
