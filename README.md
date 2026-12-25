# modulr

A small, framework-aware Go CLI for creating a consistent, feature-based frontend architecture.

`modulr` is intentionally dependency-free: it uses the Go standard library, calls the official JavaScript project scaffolders when it needs to create a new application, and writes only the architecture files it owns.

## What it does

- Initializes the application/shared directory structure in an existing frontend project.
- Creates a new React + TypeScript project using Vite, Next.js, or TanStack Start when no project exists.
- Detects the framework from `package.json` in an existing project.
- Generates feature modules with `client`, `server`, and `common` boundaries.
- Asks whether to create starter source files or only the directory structure.
- Generates a minimal generic TypeScript `DataTable` starter.
- Refuses to overwrite existing files unless `--force` is explicitly supplied.
- Supports `--dry-run` so the planned output can be reviewed before writing.

## Requirements

- Go 1.23 or later to build the CLI.
- Node.js and one supported package manager to scaffold a new JavaScript project.
- Existing projects must have a `package.json`.

## Build and install

From this repository:

```bash
go test ./...
go build -o ./bin/modulr ./cmd/modulr
```

Install into the Go bin directory:

```bash
go install ./cmd/modulr
```

If this repository is published, users can install it with:

```bash
go install github.com/<owner>/modulr/cmd/modulr@latest
```

## Commands

### Initialize a new or existing project

```bash
modulr init
```

If `package.json` is present, the CLI detects the framework and adds the shared application structure.

If no frontend project is detected, it asks which framework to create:

- Vite (React + TypeScript)
- Next.js (TypeScript, App Router)
- TanStack Start (React, minimal starter)

It then asks whether to generate starter files or only create directories.

Non-interactive examples:

```bash
# Create a new Vite React + TypeScript project in ./admin
modulr init --dir ./admin --framework vite --boilerplate --yes

# Create a new Next.js project in ./web, then add only the shared folders
modulr init --dir ./web --framework next --structure-only --yes

# Initialize the current existing project and generate the app README
modulr init --dir . --boilerplate --yes
```

Supported package managers for new projects:

```bash
modulr init --dir ./web --framework vite --package-manager pnpm
```

`npm` is the default. TanStack's official CLI is invoked through `npx`; the selected package manager is passed to its project generator.

### Generate a feature module

```bash
modulr module add announcements
```

The CLI detects the existing framework and asks whether to generate boilerplate files.

```bash
# Directories only
modulr module add announcements --structure-only

# Full starter files, no prompts
modulr module add announcements --boilerplate --yes

# Preview the planned output
modulr module add payments --boilerplate --dry-run

# Target a project directory
modulr module add transactions --dir ../back-office --boilerplate
```

The generated module follows this structure:

```text
<app-root>/modules/announcements/
├── client/
│   ├── components/
│   ├── hooks/
│   ├── layouts/
│   ├── sections/
│   └── views/
├── common/
│   ├── types.ts
│   ├── enums.ts
│   ├── constants.ts
│   └── utils.ts
├── server/
│   ├── actions/
│   │   └── index.ts
│   └── schema.ts
└── index.ts
```

### Generate the shared DataTable starter

```bash
modulr table init
```

This creates a small generic table with typed column definitions, stable row keys, loading state, and empty state. It deliberately does not silently install a table engine or impose a project's query, styling, pagination, sorting, filtering, or selection strategy. Those capabilities should be added to the shared component based on the agreed application contract.

## Framework-aware layout

The application code root differs by framework because some frameworks reserve their `app` or `routes` directory for routing.

| Framework | Shared application code | Framework route directory |
|---|---|---|
| Vite | `src/app/` (or `app/` without `src/`) | `src/app/pages/` |
| Next.js | `src/application/` (or `application/`) | `src/app/` or `src/pages/` |
| TanStack Start | `src/app/` (or `app/`) | `src/routes/` |

**Why Next.js uses `application/`:** Next.js owns `src/app/` for App Router route segments. Placing `modules/`, global components, or other generic application folders inside that directory can accidentally create route segments or conflict with framework conventions. `modulr` keeps framework-independent application code beside, not inside, the reserved route directory.

The CLI does not automatically create route files for each feature. Route syntax and file conventions differ between frameworks; route adapters should be authored explicitly in the framework's route directory and import the module's exported view.

## Safety and behavior

- Existing files are skipped by default. Use `--force` only after reviewing the target files.
- `--dry-run` lists files that would be created without writing them.
- Module names are normalized to lowercase kebab-case and reject path separators or traversal strings.
- The generator validates output paths before writing.
- Files are written through temporary sibling files and renamed into place to avoid partially written individual files.
- The generator does not delete or modify existing application code, dependencies, lockfiles, or routing configuration.
- The CLI does not install additional frontend libraries for module boilerplates.

## Design principles

1. **Application framework is an adapter.** Routing and framework-specific entry points stay in their framework-owned directories.
2. **Modules own features.** Feature-specific UI, hooks, API operations, and contracts live together.
3. **Common stays portable.** Shared module types and pure utilities must not depend on browser-only or server-only runtime APIs.
4. **Shared means genuinely shared.** Global components and hooks belong in the application layer only when multiple modules need them.
5. **No forced abstraction.** Empty folders can be generated without boilerplate; additional layers are introduced only when the feature needs them.
6. **Explicit overwrite.** Existing source files are never silently replaced.

## Current scope and deliberate limitations

- New projects are scaffolded as React + TypeScript. Vite, Next.js, and TanStack Start are supported; other frameworks can be added through the project-scaffolder adapter.
- Existing project detection is based on dependencies in `package.json`. If detection is ambiguous, pass `--framework` explicitly.
- The generated feature `server/actions` directory is a home for API operations/contracts in this architecture. It is **not** an automatic implementation of Next.js Server Actions or TanStack server functions. Framework-native privileged server code needs an explicit server-only adapter and must never be imported into a client bundle.
- The DataTable command generates a typed rendering baseline, not a complete enterprise table engine. It is a starting point for the shared table API and should be extended deliberately.
- The current generator does not merge route configuration or edit `package.json` scripts.

## Development

```bash
go test ./...
go vet ./...
go run ./cmd/modulr --help
```

Contributions should include tests for framework detection, path safety, overwrite behavior, and generated output.
