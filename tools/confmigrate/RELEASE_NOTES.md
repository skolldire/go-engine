# D57 — confmigrate / L10

D57 aprobado y precisión Kafka única heredada→kafka.instances.default aprobada por el usuario. Inventario: providers usan ConfigKey de la tabla versionada en config/README; Kafka es singular, engine lee router/log/health. Esta herramienta convierte estructura, no semántica interna ni campos de adaptadores; fieldMappings queda vacío para L11–L17.

| Origen | Destino | Acción | Prueba |
|---|---|---|---|
| Secciones de ConfigKey heredadas | tabla D57 | renombrar22 secciones | all-sections golden y tabla unitaria |
| Lista [{nombre:cfg}] / mapa de instancias | sección.instances | adaptar nombres válidos/únicos | golden/listas/mapas y rechazo |
| Kafka Config única | kafka.instances.default | conservar con aviso | golden y test de idempotencia |
| Comentarios/estilo/anchors | yaml.Node movidos | conservar en lo posible | golden y aliases cíclicos acotados |
| Campos de adaptadores | sin cambio | diferir L11–L17 | salida conserva campos |
| Escritura de configuración | stdout / -o separado | impedir entrada, -check sin escritura | tests CLI |

Preflight y estado inicial compartido en RELEASING.md L10: feature/split9ad4b71 con L8 staged; observado commit externo09b9b16, índice preservado. Go1.27.4 completo local macOS ARM64; biblioteca fmt compila. Sin actualizaciones de dependencias/directivas existentes. YAMLv3.0.6 y sumas se toman del repo/caché, sin descargas.

Decisiones internas: input1MiB, documento único mapa, profundidad128, colisiones antiguo/nuevo rechazadas. Nodos movidos conservan identidad; un alias como sección que requiere reestructuración se rechaza explícitamente, sin cambiar el target compartido. Las referencias a anchors movidos se verifican y conservan. Unknown sections se conservan con aviso; nombres inválidos/duplicados o formas singulares inválidas se rechazan sin imprimir valores. Sin API pública de librería ni goroutines/servicios.

Ejecutado PASS:

```sh
make check-module M=tools/confmigrate MODE=quick
make check-module M=tools/confmigrate MODE=fuzz
scripts/check-module.sh tools/confmigrate deps
(cd tools/confmigrate && GOWORK=off go test -race -count=5 ./...)
scripts/modules.sh validate
scripts/modules.sh lint-lists
make all
make test
```

Quick genérico: race/count20 default/1/4 y vet. Golden final incluye las22 secciones, example heredado, comentarios/listas/mapas/anchors; CLI y errores unitarios. FuzzConversion30s194359 ejecuciones PASS, YAML válido e idempotencia de conversiones aceptadas. go doc y lint pasan. No Linux/CI ejecutado. Entorno GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS=-mod=readonly para guards; GOCACHE=/private/tmp/go-engine-build-cache; golangci-lint2.14.0 existente construido con Go1.27.4.

Resultados raíz/checks/guías/mutaciones y comparación de fuzz JWT antes/después en RELEASING.md L10. Logs locales ignorados en evidence/l10 no son entregables; hashes versionados en harness/legacy-inventory/D57_{SOURCES,EVIDENCE}.sha256. El catálogo registra tool/unreleased/-/basic, solo YAML como dependencia; no es biblioteca que requiera consumidores minimal/composed. Candidato v0.1.0 según D56.5, publicación L21. Sin commit, push, tags, release ni cambios de producción heredada.
