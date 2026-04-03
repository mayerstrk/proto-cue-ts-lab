# proto-cue-ts-lab

This repo is now split into four root directories:

- [`shared-domain-package`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/shared-domain-package): the shared source-of-truth package
- [`cue2proto`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/cue2proto): the Go proto backend
- [`demo-hono`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/demo-hono): a TypeScript/Hono demo server
- [`demo-chi`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/demo-chi): a Go/Chi demo server

## Shared domain package

The shared package owns:

- authored CUE files in `shared-domain-package/cue/`
- generated TypeScript in `shared-domain-package/gen/ts/`
- generated protobuf in `shared-domain-package/gen/proto/`
- the only `Makefile` for code generation

Current source schema:

```cue
package schema

Status: "draft" | "sent" | "signed" | "expired" @cuetsy(kind="type")

DurationMonths: 6 | 8 | 10 | 12 @cuetsy(kind="type")

CreateOfferRequest: {
	id:             string
	programCode:    string
	durationMonths: DurationMonths
	status:         Status
	signedAt?:      string
} @cuetsy(kind="type")
```

Generate everything from the shared package:

```sh
cd shared-domain-package
make setup
make gen
```

If you want the generator to rerun from scratch and print the full read/write log sequence:

```sh
make regen
```

Useful targets:

```sh
make regen
make gen-ts
make gen-proto
make clean
make clean-all
```

Generation logs print both input and output paths.

Cleanup behavior:

- `make clean` removes generated code and local tool/cache directories under [`shared-domain-package`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/shared-domain-package)
- `make clean-all` also removes demo temp output like [`demo-hono/dist`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/demo-hono/dist) and [`demo-chi/.gocache`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/demo-chi/.gocache)

## cue2proto

[`cue2proto/main.go`](/Users/mstark/ghq/github.com/mayerstrk/proto-cue-ts-lab/cue2proto/main.go) is a Go backend that reads one CUE file and writes one `.proto` file:

```sh
cd cue2proto
go run . ../shared-domain-package/cue/cuetsy.cue ../shared-domain-package/gen/proto/cuetsy.proto
```

Current supported subset:

- top-level package declaration
- top-level literal union aliases
- top-level object types
- optional fields
- references from object fields to union aliases

## demo-hono

The Hono demo keeps a local `domain/` folder that re-exports types from the shared package:

- `demo-hono/src/domain/index.ts`
- `demo-hono/src/domain/validate.ts`
- `demo-hono/src/domain/proto-client.ts`

Current behavior:

- request payloads are validated with `cue vet` against the shared CUE schema
- the proto client is a stubbed wrapper function for now

Before running it, generate the shared artifacts:

```sh
cd shared-domain-package
make gen
```

Then in another shell:

```sh
cd demo-hono
pnpm install
pnpm dev
```

To remove the Hono build output directly:

```sh
cd demo-hono
pnpm clean
```

## demo-chi

The Chi demo mirrors the same structure on the Go side:

- `demo-chi/domain/domain.go`
- `demo-chi/domain/validate.go`
- `demo-chi/domain/proto_client.go`

Current behavior:

- request payloads are validated against the shared CUE schema using the CUE Go API
- the proto client is a stubbed wrapper function for now

Run it with:

```sh
cd demo-chi
go mod tidy
GOCACHE=$(pwd)/.gocache go run .
```

## What is real vs stubbed

Real:

- shared CUE source layout
- Makefile-driven generation
- `cuetsy` TypeScript generation into a separate output directory
- Go proto generation into a separate output directory
- Hono-side CUE request validation entrypoint
- Chi-side CUE request validation entrypoint

Stubbed for now:

- actual generated protobuf client code in TS
- actual generated protobuf client code in Go
- service definitions and network transport
- conditional-field lowering to Protovalidate CEL
