# Femora

**Build with structure.**

Femora is a lightweight, framework-aware CLI for establishing consistent, feature-oriented frontend architectures.

Built in Go, Femora helps developers scaffold new frontend applications, introduce a maintainable application structure into existing projects, and generate self-contained feature modules without imposing unnecessary dependencies, libraries, or architectural complexity.

It provides a practical foundation for building applications that remain organised as they grow.

Femora currently supports **React + TypeScript** projects built with Vite, Next.js, and TanStack Start.

---

## Why Femora?

Frontend applications often begin with a simple structure. As features accumulate, however, application code can become increasingly difficult to organise.

Components, hooks, API operations, types, utilities, and business logic gradually spread across unrelated directories. Shared code becomes difficult to distinguish from feature-specific code, and introducing new features can mean navigating an inconsistent collection of conventions.

Femora addresses this problem by providing a consistent architectural starting point.

Rather than prescribing a complete application architecture or introducing an opinionated framework, it establishes clear boundaries between:

- **Application infrastructure:** Routing, global components, configuration, hooks, and shared utilities.
- **Feature modules:** Components, views, layouts, hooks, API operations, and feature-specific contracts.
- **Common module code:** Types, enums, constants, and portable utilities shared within a feature.
- **Framework-specific integration:** Routing and framework-native entry points that remain within their respective framework conventions.

The goal is simple: make applications easier to understand, extend, maintain, and evolve.

## Features

- **Project initialization:** Create a new React + TypeScript application or introduce Femora's architecture into an existing project.
- **Framework awareness:** Detect supported frontend frameworks from project dependencies and apply the appropriate directory layout.
- **Feature-based architecture:** Generate modules with clearly separated `client`, `server`, and `common` boundaries.
- **Flexible generation:** Choose between creating directory structures only or generating starter source files.
- **DataTable starter:** Generate a minimal, generic, strongly typed TypeScript table component.
- **Safe file generation:** Avoid overwriting existing files unless explicitly instructed with `--force`.
- **Dry-run support:** Preview planned file generation without modifying the project.
- **Dependency-free CLI:** Built entirely with the Go standard library.
- **Official project scaffolders:** Delegate new application creation to the official framework scaffolding tools.

Femora writes only the architecture and starter files it owns. It does not attempt to take control of the application's existing dependencies, routing configuration, or build setup.

---

## Requirements

| Requirement | Version / Details |
|---|---|
| Go | 1.23 or later |
| Node.js | Required when creating a new frontend project |
| Package manager | npm, pnpm, or another supported manager |
| Existing project | Must contain a `package.json` |

Go is required to build and run Femora. Node.js and a package manager are needed only when scaffolding a new JavaScript application.

## Installation

### Build from source

Clone the repository:

```bash
git clone https://github.com/<owner>/femora.git
cd femora
```

Run the test suite:

```bash
go test ./...
```

Build the executable:

```bash
go build -o ./bin/femora ./cmd/femora
```

Run it:

```bash
./bin/femora --help
```

### Install with Go

```bash
go install github.com/<owner>/femora/cmd/femora@latest
```

Ensure that your Go binary directory is available in your system's `PATH`.

> Replace `<owner>` with the actual GitHub organisation or account after the repository is published.

---

# Commands

Femora provides three primary commands:

```text
femora init
femora module add
femora table init
```

Run the global help command to explore available commands and flags:

```bash
femora --help
```

---

## 1. Initialize a project

```bash
femora init
```

The `init` command establishes Femora's application architecture in a new or existing frontend project.

It supports two workflows.

### Initialize an existing project

When a `package.json` is present, Femora inspects the project's dependencies, identifies the frontend framework, and determines the appropriate application directory.

It then asks whether to generate starter source files or create the directory structure only.

For example:

```bash
cd my-application
femora init
```

Femora does not replace the existing application structure. It adds the directories and files required for its architecture while preserving existing project code.

### Create a new project

When no existing frontend project is detected, Femora prompts you to select a supported framework.

Available frameworks:

| Framework | Project configuration |
|---|---|
| Vite | React + TypeScript |
| Next.js | TypeScript with App Router |
| TanStack Start | React with a minimal starter |

After selecting a framework, Femora invokes its official project scaffolder and establishes the application architecture in the generated project.

You can choose whether to generate starter source files or create directories only.

### Non-interactive initialization

Femora supports flags for automation, scripts, and repeatable project setup.

**Create a new Vite application:**

```bash
femora init \
  --dir ./admin \
  --framework vite \
  --boilerplate \
  --yes
```

**Create a new Next.js application with directories only:**

```bash
femora init \
  --dir ./web \
  --framework next \
  --structure-only \
  --yes
```

**Initialize an existing project:**

```bash
femora init \
  --dir . \
  --boilerplate \
  --yes
```

**Select a package manager:**

```bash
femora init \
  --dir ./web \
  --framework vite \
  --package-manager pnpm
```

npm is the default package manager.

For TanStack Start, Femora invokes the official CLI through `npx` and passes the selected package manager to its project generator.

### Initialization options

| Flag | Description |
|---|---|
| `--dir` | Target project directory |
| `--framework` | Explicitly select a supported framework |
| `--boilerplate` | Generate starter source files |
| `--structure-only` | Generate directories without starter source files |
| `--yes` | Accept defaults and suppress interactive prompts |
| `--package-manager` | Select the package manager for new projects |
| `--force` | Allow replacement of existing generated files |
| `--dry-run` | Preview planned changes without writing files |

---

## 2. Generate a feature module

```bash
femora module add announcements
```

The `module add` command generates a feature module inside the application's modules directory.

A feature module groups the code responsible for a particular business capability or application domain.

Examples include:

- `announcements`
- `authentication`
- `payments`
- `transactions`
- `inventory`
- `users`
- `subscriptions`

Femora detects the project's framework and places the module in the appropriate application directory.

It then asks whether to generate starter source files or create the directory structure only.

### Examples

**Generate directories only:**

```bash
femora module add announcements --structure-only
```

**Generate the complete starter structure without prompts:**

```bash
femora module add announcements --boilerplate --yes
```

**Preview the planned output:**

```bash
femora module add payments --boilerplate --dry-run
```

**Target another project:**

```bash
femora module add transactions \
  --dir ../back-office \
  --boilerplate
```

### Generated module structure

With boilerplate generation enabled, a feature module follows this structure:

```text
modules/
└── announcements/
    ├── client/
    │   ├── components/
    │   ├── hooks/
    │   ├── layouts/
    │   ├── sections/
    │   └── views/
    │
    ├── common/
    │   ├── types.ts
    │   ├── enums.ts
    │   ├── constants.ts
    │   └── utils.ts
    │
    ├── server/
    │   ├── actions/
    │   │   └── index.ts
    │   └── schema.ts
    │
    └── index.ts
```

### Understanding the module boundaries

**Client**

Contains feature-specific presentation and browser-side application code.

| Directory | Responsibility |
|---|---|
| `components/` | Reusable UI components belonging to the feature |
| `hooks/` | Feature-specific client hooks |
| `layouts/` | Feature-level layout compositions |
| `sections/` | Larger UI sections assembled from components |
| `views/` | Feature views consumed by application routes |

**Common**

Contains portable code shared across the feature's client and server boundaries.

| File | Responsibility |
|---|---|
| `types.ts` | TypeScript interfaces and type definitions |
| `enums.ts` | Feature-specific enumerations |
| `constants.ts` | Static configuration and constants |
| `utils.ts` | Pure, reusable utility functions |

Common code should remain independent of browser-only and server-only runtime APIs.

**Server**

Provides a logical home for feature-specific API operations, request contracts, and validation schemas.

| Directory / File | Responsibility |
|---|---|
| `actions/` | Feature-specific API operations and action abstractions |
| `schema.ts` | Feature-specific data and validation contracts |

The `server/actions` directory is an architectural convention. It does not automatically implement Next.js Server Actions, TanStack server functions, or privileged backend execution.

Framework-native server functionality should be implemented through explicit framework-specific adapters.

**Module entry point**

The root `index.ts` provides a deliberate public entry point for exposing the feature's supported exports.

This helps other application areas consume a feature without depending on its internal directory structure.

---

## 3. Generate the shared DataTable starter

```bash
femora table init
```

The `table init` command generates a minimal, generic TypeScript DataTable starter in the shared application layer.

It is intended to provide a consistent foundation for table rendering across application features.

The generated starter includes:

- Generic row typing.
- Typed column definitions.
- Stable row-key support.
- Loading state.
- Empty state.
- A minimal rendering abstraction.

### Deliberate scope

Femora does not silently install a table engine or impose a particular implementation strategy.

The generated DataTable is not intended to be a complete enterprise table solution.

Capabilities such as the following should be introduced according to the application's requirements:

- Server-side and client-side pagination.
- Sorting.
- Filtering.
- Row selection.
- Column visibility.
- Column resizing.
- Virtualization.
- Query integration.
- Framework-specific styling.

This keeps the initial abstraction small and avoids committing projects to unnecessary dependencies or assumptions.

---

# Framework-aware architecture

Different frontend frameworks reserve different directories for routing and application entry points.

Femora accounts for these differences when generating the application structure.

### Directory conventions

| Framework | Shared application code | Framework route directory |
|---|---|---|
| Vite | `src/app/` or `app/` | `src/app/pages/` |
| Next.js | `src/application/` or `application/` | `src/app/` or `src/pages/` |
| TanStack Start | `src/app/` or `app/` | `src/routes/` |

The exact location depends on whether the project uses a `src/` directory.

### Why Next.js uses `application/`

Next.js App Router reserves `src/app/` for route segments, layouts, loading states, error boundaries, and other framework-recognised files.

Placing generic application folders such as `modules/`, global components, or shared utilities inside this directory can introduce unintended route segments or conflict with framework conventions.

Femora therefore uses:

```text
src/
├── app/
│   ├── dashboard/
│   ├── users/
│   └── ...
│
└── application/
    ├── components/
    ├── configs/
    ├── hooks/
    ├── lib/
    └── modules/
        └── announcements/
```

This preserves the distinction between framework-managed routing and framework-independent application architecture.

### Routing remains framework-owned

Femora does not automatically generate route files for every feature.

Routing conventions differ across frameworks, and each framework should retain control of its routing layer.

Instead, application routes should import the appropriate exported feature view.

Conceptually:

```text
Framework route
      |
      v
Feature view
      |
      v
Feature components
      |
      v
Feature hooks and operations
```

This keeps routing separate from feature implementation and makes feature modules easier to reuse and evolve.

---

# Design principles

Femora is built around a small set of architectural principles.

### 1. The framework is an adapter

Framework-specific routing, entry points, and runtime integrations remain in framework-owned directories.

The feature architecture should not depend unnecessarily on the framework used to render it.

### 2. Features own their implementation

Feature-specific components, hooks, layouts, views, API operations, and contracts belong together.

A developer should be able to understand a feature without navigating unrelated application directories.

### 3. Common code remains portable

Types, constants, enums, and pure utilities should not depend on browser-only or server-only runtime APIs.

This makes common contracts easier to share and test.

### 4. Shared code must be genuinely shared

Not every component belongs in a global components directory.

Code should move into the shared application layer when multiple features genuinely need it.

Otherwise, it should remain within the feature that owns it.

### 5. Start with structure, introduce complexity deliberately

Not every feature requires multiple layers of abstraction.

Femora supports structure-only generation so developers can introduce additional implementation layers when the requirements justify them.

### 6. Preserve framework conventions

Femora should complement the conventions of the selected framework, not fight against them.

Application architecture and framework routing should remain clearly separated.

### 7. Existing code deserves protection

Generated files should never silently replace existing application code.

Overwriting must be explicit and intentional.

---

# Safety and file generation

Femora is designed to be conservative when modifying existing projects.

Its file-generation behaviour follows these rules:

- **No silent overwrites:** Existing files are skipped by default.
- **Explicit replacement:** `--force` must be supplied before existing generated files can be replaced.
- **Dry-run previews:** `--dry-run` displays the planned output without writing files.
- **Path validation:** Module names and output paths are validated before generation.
- **Safe module naming:** Module names are normalised to lowercase kebab-case and reject path separators and path traversal strings.
- **Atomic individual file writes:** Files are written through temporary sibling files and renamed into place to reduce the risk of partially written files.
- **No destructive project modifications:** Femora does not delete or modify unrelated application code, dependencies, lockfiles, or routing configuration.
- **No implicit frontend dependencies:** Module boilerplates do not install additional frontend libraries.

These safeguards make Femora suitable for introducing a consistent architecture into an existing codebase without taking ownership of the project's existing implementation.

---

# Current scope and limitations

Femora intentionally keeps its initial scope focused.

### Supported frameworks

New projects are currently scaffolded as React + TypeScript applications using:

- Vite.
- Next.js.
- TanStack Start.

Additional frameworks can be introduced through the project-scaffolder adapter.

### Framework detection

Existing project detection is based on dependencies declared in `package.json`.

When framework detection is ambiguous, specify the framework explicitly using `--framework`.

### Server architecture

The generated `server/actions` directory is a convention for organising API operations and related contracts.

It is not an automatic implementation of:

- Next.js Server Actions.
- TanStack server functions.
- Backend services.
- Server-side authentication or authorisation.
- Privileged server execution.

Framework-native server code must be implemented through explicit server-only adapters and must never be imported into client bundles.

### DataTable

The generated DataTable is a typed rendering baseline, not a complete table engine.

Its purpose is to establish a shared starting point without forcing a particular table library, data-fetching strategy, or styling system.

### Configuration management

Femora currently does not automatically:

- Merge framework route configurations.
- Generate feature routes.
- Modify `package.json` scripts.
- Install additional frontend dependencies.
- Configure authentication or authorisation.
- Generate backend services.

These responsibilities remain explicit application-level decisions.

---

# Development

### Run tests

```bash
go test ./...
```

### Run static analysis

```bash
go vet ./...
```

### Build the CLI

```bash
go build -o ./bin/femora ./cmd/femora
```

### Run locally

```bash
go run ./cmd/femora --help
```

### Test initialization

```bash
go run ./cmd/femora init --help
```

### Test module generation

```bash
go run ./cmd/femora module add announcements --help
```

### Contribution guidelines

Contributions should preserve Femora's architectural principles and include appropriate tests.

In particular, changes to the generator should cover:

- Framework detection.
- Framework-specific directory resolution.
- Module-name validation.
- Path traversal protection.
- Existing-file overwrite behaviour.
- Dry-run behaviour.
- Generated directory structures.
- Generated source-file contents.
- Project-scaffolder invocation.

Keep the CLI lightweight and avoid introducing dependencies unless there is a clear technical justification.

---

# Project philosophy

Femora is not another frontend framework, component library, or application runtime.

It is a structural development tool.

It provides a consistent foundation while leaving implementation decisions where they belong: with the developers and teams building the application.

**Start with structure. Grow with intention. Build with Femora.**