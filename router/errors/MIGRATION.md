# Migration

Experimental candidate; legacy production and consumers are unchanged. There are no aliases, compatibility bridges or deprecations.

| Before | Explicit replacement |
|---|---|
| http.Error or ad hoc JSON | NewResponder and the approved Problem Details schema |
| CommonApiError Code/Msg/Details map | Caller Classify returning public Problem Status/Code/Title/Details text |
| err.Error published by a handler | Authorized static/public fields; unknown errors map to a generic 500 |
| Inferred business/driver status | Caller errors.Is/errors.As classification |
| Implicit context/request ID | Optional RequestID accessor; no header lookup/generation |
| Logger inside error handling | Application observation of private causes |
| Nil context replaced by Background | ErrNilContext |
| Ignored serialization/write failures | Write returns writer errors or io.ErrShortWrite |
| Repeated responses after failure | One response boundary before committing headers |

Successful response handling returns nil, not the original business error. Invalid classification writes the fixed fallback and returns ErrInvalidProblem; this error can coexist with a writer error. Details is a bounded public string, not the legacy details map. Request ID is body-only. The caller owns routing, recovery, logging and lifecycle. Existing CommonApiError.Error may format private causes; the new responder never invokes it automatically.


## D57 — Identificadores heredados

No hay aliases ni equivalencia automática. Las siguientes sustituciones requieren adaptar el caller al contrato del módulo.

| Identificador heredado completo | Sustituto | Ruptura |
|---|---|---|
| `pkg/utilities/error_handler.CodeBadRequest` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeConflict` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeForbidden` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeInternalError` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeNotFound` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeUnauthorized` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CodeValidationFailed` | Problem.Code definido por Classify | No existe catálogo universal de códigos; el caller selecciona Status/Code/Title públicos. |
| `pkg/utilities/error_handler.CommonApiError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.CommonApiError.Error` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.CommonApiError.Is` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.CommonApiError.Unwrap` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.CommonApiError.WithDetail` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.CommonApiError.WithRequestID` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.HandleApiErrorResponse` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.HandleApiErrorResponseCtx` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.HandleApiErrorResponseLegacy` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.HandleApiErrorResponseWithRequest` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.HandleApiErrorResponseWithRequestLegacy` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewBadRequestError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewCommonApiError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewConflictError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewForbiddenError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewInternalError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewNotFoundError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewUnauthorizedError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.NewValidationError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
| `pkg/utilities/error_handler.WrapError` | routererrors.Problem / NewResponder | Clasificación explícita; sin constantes universales de negocio, JSON RFC9457 y nunca err.Error público. |
