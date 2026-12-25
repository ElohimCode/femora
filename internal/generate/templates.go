package generate

import (
	"fmt"
	"path/filepath"
	"strings"
)

type ModuleOptions struct {
	Name        string
	AppRoot     string
	Boilerplate bool
}

func ModuleFiles(opts ModuleOptions) []File {
	base := filepath.ToSlash(filepath.Join(opts.AppRoot, "modules", opts.Name))
	paths := []string{
		"client/components", "client/hooks", "client/layouts", "client/sections", "client/views",
		"common", "server/actions",
	}
	files := make([]File, 0, len(paths)+10)
	if !opts.Boilerplate {
		for _, p := range paths {
			files = append(files, File{Path: filepath.Join(base, p, ".gitkeep")})
		}
		return files
	}
	pascal := pascalCase(opts.Name)
	plural := strings.ToLower(opts.Name)
	files = append(files,
		File{Path: filepath.Join(base, "common", "types.ts"), Content: fmt.Sprintf("export interface %s {\n  id: string;\n  // Add feature-specific fields here.\n}\n", pascal)},
		File{Path: filepath.Join(base, "common", "enums.ts"), Content: "// Add feature-specific enums or string unions here.\n"},
		File{Path: filepath.Join(base, "common", "constants.ts"), Content: fmt.Sprintf("export const %s_MODULE_NAME = %q;\n", upperSnake(opts.Name), opts.Name)},
		File{Path: filepath.Join(base, "common", "utils.ts"), Content: "// Keep utilities pure and safe to import from both client and server code.\n"},
		File{Path: filepath.Join(base, "server", "schema.ts"), Content: "// Keep request validation schemas and payload contracts here.\n// Add your validation library only if the project uses one.\n"},
		File{Path: filepath.Join(base, "server", "actions", "index.ts"), Content: fmt.Sprintf("// Backend operations for the %s module.\n// Keep endpoint details out of UI components.\n\nexport async function list%s() {\n  throw new Error(\"Implement the %s list API operation.\");\n}\n", opts.Name, pascal, opts.Name)},
		File{Path: filepath.Join(base, "client", "components", fmt.Sprintf("%s-empty-state.tsx", plural)), Content: fmt.Sprintf("type %sEmptyStateProps = {\n  message?: string;\n};\n\nexport function %sEmptyState({ message = %q }: %sEmptyStateProps) {\n  return <p>{message}</p>;\n}\n", pascal, pascal, "No records found.", pascal)},
		File{Path: filepath.Join(base, "client", "hooks", fmt.Sprintf("use-%s.ts", plural)), Content: fmt.Sprintf("import { list%s } from \"../../server/actions\";\n\nexport function use%s() {\n  // Connect this operation to the project's server-state solution.\n  return { query: list%s };\n}\n", pascal, pascal, pascal)},
		File{Path: filepath.Join(base, "client", "layouts", fmt.Sprintf("%s-layout.tsx", plural)), Content: fmt.Sprintf("import type { ReactNode } from \"react\";\n\ntype Props = { children: ReactNode };\n\nexport function %sLayout({ children }: Props) {\n  return <section>{children}</section>;\n}\n", pascal)},
		File{Path: filepath.Join(base, "client", "sections", fmt.Sprintf("%s-list-section.tsx", plural)), Content: fmt.Sprintf("import { %sEmptyState } from \"../components/%s-empty-state\";\n\nexport function %sListSection() {\n  // Replace this placeholder with feature data and the shared DataTable.\n  const items: unknown[] = [];\n  if (items.length === 0) return <%sEmptyState />;\n  return <div>{/* Render feature rows here. */}</div>;\n}\n", pascal, plural, pascal, pascal)},
		File{Path: filepath.Join(base, "client", "views", fmt.Sprintf("%s-list-view.tsx", plural)), Content: fmt.Sprintf("import { %sLayout } from \"../layouts/%s-layout\";\nimport { %sListSection } from \"../sections/%s-list-section\";\n\nexport function %sListView() {\n  return (\n    <%sLayout>\n      <%sListSection />\n    </%sLayout>\n  );\n}\n", pascal, plural, pascal, plural, pascal, pascal, pascal, pascal)},
		File{Path: filepath.Join(base, "index.ts"), Content: fmt.Sprintf("export { %sListView } from \"./client/views/%s-list-view\";\nexport type { %s } from \"./common/types\";\n", pascal, plural, pascal)},
	)
	return files
}

func AppStructureFiles(appRoot string, boilerplate bool) []File {
	paths := []string{"components", "configs", "hooks", "lib", "modules"}
	if appRoot != "" { /* appRoot is already relative to project root */
	}
	files := make([]File, 0, len(paths)+1)
	for _, p := range paths {
		files = append(files, File{Path: filepath.Join(appRoot, p, ".gitkeep")})
	}
	if boilerplate {
		files = append(files, File{Path: filepath.Join(appRoot, "README.md"), Content: "# Application layer\n\nShared application infrastructure and feature modules live here. Keep framework-specific route entry points in the framework's route directory.\n"})
	}
	return files
}

func TableFiles(appRoot string) []File {
	base := filepath.Join(appRoot, "components", "data-table")
	return []File{
		{Path: filepath.Join(base, "types.ts"), Content: `import type { ReactNode } from "react";

export type DataTableColumn<TData> = {
  id: string;
  header: ReactNode;
  cell: (row: TData) => ReactNode;
};

export type DataTableProps<TData> = {
  data: TData[];
  columns: DataTableColumn<TData>[];
  getRowId: (row: TData) => string;
  loading?: boolean;
  emptyMessage?: string;
};
`},
		{Path: filepath.Join(base, "data-table.tsx"), Content: `import type { DataTableProps } from "./types";

export function DataTable<TData>({
  data, columns, getRowId, loading = false, emptyMessage = "No records found.",
}: DataTableProps<TData>) {
  if (loading) return <div role="status">Loading…</div>;
  if (data.length === 0) return <div>{emptyMessage}</div>;

  return (
    <div style={{ overflowX: "auto" }}>
      <table>
        <thead>
          <tr>{columns.map((column) => <th key={column.id}>{column.header}</th>)}</tr>
        </thead>
        <tbody>
          {data.map((row) => (
            <tr key={getRowId(row)}>
              {columns.map((column) => <td key={column.id}>{column.cell(row)}</td>)}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
`},
		{Path: filepath.Join(base, "index.ts"), Content: `export { DataTable } from "./data-table";
export type { DataTableColumn, DataTableProps } from "./types";
`},
	}
}

func pascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}
func upperSnake(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(s, "-", "_"), " ", "_"))
}
