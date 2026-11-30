# Working in this repository

**English** · [Russian](AGENTS.ru.md)

## Required use of Serena

Use Serena to find, read and manually edit repository files. This applies to Go and TypeScript/TSX source files, tests, configuration and Markdown, including `AGENTS.md`. At the start of each session, call `initial_instructions` and verify that the repository root is the active project. If another project is active, call `activate_project`. Run the required operations through `serena_repl`.

- Find files with `s.fs.find_file` and search their contents with `s.fs.search_for_pattern`. Use `s.fs.read_file` to read documentation, configuration or individual lines.
- Navigate code with `s.lsp.get_symbols_overview` and `s.lsp.find_symbol`. Before changing a signature, find its call sites with `s.lsp.find_referencing_symbols`.
- Replace a function or method with `s.edit.replace_symbol_body` and rename a symbol with `s.lsp.rename_symbol`. Use `s.edit.replace_content` for targeted edits to code or text and `s.fs.create_text_file` for new files.
- After changing Go or TypeScript, check diagnostics for the affected files with `s.lsp.get_diagnostics_for_file`.

Use the project's native commands for Git, formatting, building and testing. If a Serena operation is unavailable, check the active project and try an appropriate Serena file operation. Use `rg`, `apply_patch` or another external tool only for the specific search or edit that Serena could not complete. In that case, report which call failed and what you used in its place.

## Development and documentation

Follow current stable practices for Go, TypeScript, React, the Grafana SDK and their libraries. Check APIs against official documentation, respect the minimum supported Grafana version and update lockfiles alongside dependencies. Before handing over changes, run the checks in the [development guide](docs/development.md).

Keep the Russian and English READMEs focused on the steps from installation to the first notification. Document architecture, protocols, builds and troubleshooting in `docs/`. Use filenames without a language suffix for English documents and `.ru.md` for their Russian translations. Keep both versions in sync. Use fictional IDs and placeholders for secrets in examples.
