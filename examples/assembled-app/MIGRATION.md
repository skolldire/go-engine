# Migration

| Legacy identifier or capability | Replacement | Difference |
|---|---|---|
| `example/internal/handler.NewOrder` | HTTP routes in app.go | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/handler.Order` | HTTP routes in app.go | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/handler.Order.Create` | HTTP routes in app.go | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/handler.Order.Get` | HTTP routes in app.go | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/handler.Order.Register` | HTTP routes in app.go | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.Cache` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.NewOrderRepository` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.Order` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.OrderRepository` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.OrderRepository.Find` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/repository.OrderRepository.Save` | SQL-backed order storage with Redis cache writes | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.CreateOrder` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.CreateOrder.Execute` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.ErrInvalidOrder` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.GetOrder` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.GetOrder.Execute` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.NewCreateOrder` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.NewGetOrder` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `example/internal/usecase.Orders` | Application-side validation and operations in the orders handlers | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
| `cap:example.end-to-end` | Presets and application-owned engine.Stack | The standalone sample uses PUT by order ID and a JSON document. It gives the application ownership of dependencies and shutdown. |
