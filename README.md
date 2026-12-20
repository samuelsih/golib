# golib

A collection of small, focused Go packages. Each package is a separate module.

## Packages

- [assert](./assert): assertion library for `*testing.T`
- [concx](./concx): concurrency utilities (`ForEach`, `ForEachRes`, `Fence`, `Sleep`)
- [container/list](./container/list): generic doubly linked list
- [cryptx](./cryptx): Argon2id password hashing (`Argon2EncodePassword`, `Argon2ComparePassword`, `Argon2DefaultParams`)
- [httpx](./httpx): HTTP router with error-returning handlers and some builtin middleware
- [websrv](./websrv): OpenAPI spec builder with an HTTP UI on top of [httpx](./httpx)
- [reflectx](./reflectx): extra reflection utilities
- [slogx](./slogx): extra slog utilities
- [stringx](./stringx): extra string utilities
- [slicex](./slicex): extra slice utilities
