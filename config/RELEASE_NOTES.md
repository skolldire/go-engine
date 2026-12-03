# config candidate — not released

Proposed config/v0.1.0, pending owner approval at E6. Go 1.27.4.
D34 revised uses mapstructure/v2 v2.5.0 with strict hooks, legacy MatchName and
mapstructure tags; env.Resolver is public. JSON remains strictly bounded and
precise, with the approved Decoder/UseNumber/token replacement for jsontext.

Viper is only in the independent config/viper module. Engine is unchanged.
Experimental config tags are retired before release; see MIGRATION.md.
E6 manifest/authorization and E7 tag consumers are deferred; no stable release
or tag is created. Qualification evidence is kept in the local archive described in [RELEASING.md](../RELEASING.md).


## D57 — L10/L10b/L10c, aceptación local

D57 y precisión Kafka aprobadas. Snapshot.Keys devuelve claves hijas lexicográficas en slice nuevo; raíz vacía, ausente envuelve ErrSectionMissing, ruta inválida/no-mapa es ConfigError. No cambia Load/Decode ni directivas/dependencias existentes. Convención de secciones y dos instancias decodificadas sobre defaults locales en README. No Source de compatibilidad para listas.

Preflight 2026-11-17 feature/split: Go1.27.4 completo darwin/arm64, HEAD inicial9ad4b71 y cambios L8 staged (registro íntegro en RELEASING.md L10); se observó después commit externo09b9b16. D57 no modifica índice ni se atribuye L8.

PASS: make check-module M=config MODE=quick (race/count20 default/1/4+vet); MODE=fuzz (cinco targets30s:1086545,490538,1278841,1862034,214123 ejecuciones); consumidores offline config/config-viper/config-yaml; make all y make test finales con acceso loopback; módulos validate/lint-lists; harness check/guides239 filas. Snapshot.Keys tests cubren raíz/anidado/vacío/ausente/no-mapa/ruta inválida/orden/independencia. go doc revisado; comentarios/lint por D57. La comparación AST confirma que los cambios de documentación no alteran producción previa.

Entorno: PATH=/Users/seven/sdk/go1.27.4/bin y linter existente del caché; GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOCACHE=/private/tmp/go-engine-build-cache. No Linux ejecutado. Comandos/logs/hash detallados en RELEASING.md L10 y harness/legacy-inventory/D57_{SOURCES,EVIDENCE}.sha256. Los logs son ignorados, no entregables. Versión no modificada, sin publicación/tag. Providers L20 y campos internos de adaptadores siguen pendientes.
