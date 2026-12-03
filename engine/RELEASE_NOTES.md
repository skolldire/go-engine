# v0.1.0

The engine module exposes opt-in configuration loading, strict named instance
decode, and a zero-value LIFO shutdown stack. The application retains typed
provider results and registers its own resources for cleanup. Shutdown joins
named errors and uses a caller-supplied context.
