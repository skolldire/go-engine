# legacy-inventory

Nonpublished harness (kind `harness`, track `none`) for the parity audit of lot L6. Standard library only; it requires nothing and is required by nothing.

It lists every exported identifier of the legacy go-engine code and checks a parity matrix against that list.

```sh
cd harness/legacy-inventory
GOWORK=off go run . inventory ../..                                    # TSV: module, package, kind, identifier, doc
GOWORK=off go run . check ../.. ../../docs/modularization/parity.md    # exhaustiveness and count per status
```

## What counts as legacy

The scope is derived from `modules.tsv`, not maintained by hand: every module on the `coordinated` track, plus `example`. Nested modules are separate boundaries and are not descended into, which keeps the new standalone modules out of the inventory. Test files, `testdata`, hidden directories and files with " 2" in their name are skipped.

An identifier is an exported constant, variable, type or function, or an exported method of an exported type, named `<package dir>.<Name>` or `<package dir>.<Type>.<Method>`. A name declared in two files under different build tags counts once. The `doc` column is the first sentence of the declaration's comment, bounded to 160 characters, or empty.

## What `check` verifies

A matrix row is a Markdown table row whose first cell is the identifier in backticks and whose fourth cell is one of `MIGRADO`, `MIGRADO CON RUPTURA`, `PLANIFICADO`, `HUECO`, `DESCARTE PROPUESTO`, `DESCARTE APROBADO` (D56). Rows whose identifier starts with `cap:` are capabilities. They have no declaration to compare against and are only counted.

`check` fails (exit 1) when an identifier has no row, has more than one, a row names something that is not an exported legacy identifier, or a status is unknown. It prints the count per status for identifiers and capabilities. It does not judge whether a status is right; that is the matrix's evidence column.

The parity matrix lives in `docs/`, which is git-ignored, so the check runs locally and is not part of CI.


## D57 — Evidencia de las guías

Después de cada lote, ejecutar check y `GOWORK=off go run . guides ../.. ../../docs/modularization/parity.md`. guides exige que cada MIGRADO CON RUPTURA enlace una guía que contenga el identificador completo (incluidas capacidades); cada MIGRADO debe enlazar un archivo _test.go existente con la función Test indicada en el texto del enlace. Imprime todos los identificadores que faltan y sale con1. No prueba equivalencia semántica ni reemplaza la revisión de la tabla. Tests de mutación verifican guía sin identificador y test eliminado y función Test eliminada.

Run `GOWORK=off go run . aws-api ../..` from this module to check the
compiler's exported types of the new AWS modules. The checker permits SDK
types through a Raw method and checks aliases, type arguments and nested
exported members.

## How the inventory is built

- "Legacy" is derived from the catalog, not kept by hand: the modules on the coordinated track plus the example application. Nested modules are separate boundaries and are never descended into, which keeps the new standalone modules out of the inventory.
- Each row is one exported identifier: constants, variables, types, functions, and methods of exported types (named `Type.Method`). An identifier declared in two files under different build tags is listed once.
- The documentation column is the first sentence of the declaration's comment (a spec's own comment before its group's), kept on one line and bounded in length. Tabs and pipes are replaced because the output is both TSV and a Markdown table cell.
- A failed write is reported, so a closed pipe cannot produce a silently truncated inventory.
- The check compares the matrix with the inventory in both directions and counts rows per status. A matrix row starts with the identifier in backticks and carries its status in the fourth cell. Rows whose identifier starts with `cap:` are capabilities and have no declaration to compare against.
- The catalog and the matrix are read through filesystems rooted at the repository and at the matrix directory, so no path built from their data can escape them.
