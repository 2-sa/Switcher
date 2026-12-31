# Repository Guidelines

## Project Structure & Module Organization

TcNo Account Switcher is a Go/Wails v3 desktop application with a Svelte 5 and TypeScript frontend.

- Root Go files provide the entry point, filesystem services, and embedded catalogs.
- `internal/` contains backend packages: `platform/` manages platform configuration, `basic/` handles generic switching, and `steam/` and `steamguard/` implement Steam workflows.
- `frontend/src/` contains `components/`, `pages/`, `stores/`, shared `lib/` helpers, `styles/`, and translation `Resources/`. Static assets live in `frontend/public/`.
- `Platforms*.json` and `GameStats.json` define platform and statistics catalogs.
- `build/` holds OS-specific tasks and packaging assets; `docs/` contains security guidance and architecture decisions.

## Build, Test, and Development Commands

Use the Go version in `go.mod`, pnpm version in `frontend/package.json`, and matching Wails v3 CLI. Run these from the repository root:

- `pnpm --dir frontend install --frozen-lockfile`: install locked frontend dependencies.
- `wails3 task dev`: launch desktop development mode with Vite.
- `wails3 task build`: build the application for the host OS into `bin/`.
- `pnpm --dir frontend run check`: run Svelte and TypeScript checks.
- `pnpm --dir frontend run build`: build production frontend assets.
- `go test ./...`: run Go tests, including root-level tests.
- `pnpm --dir frontend run test`: run Vitest once; use `test:watch` for iteration.

The current Taskfile `test` task references a missing `cmd/` directory; use the direct test commands above.

## Coding Style & Naming Conventions

Format Go with `gofmt`; use idiomatic exported names and OS suffixes such as `_windows.go`. Match existing frontend style: two-space indentation, double-quoted TypeScript strings, PascalCase Svelte components, and camelCase helpers. No dedicated ESLint or Prettier script is configured. Regenerate Wails bindings through build tasks when backend APIs change.

## Testing Guidelines

Place Go tests beside implementation as `*_test.go`, and frontend tests as `src/**/*.test.ts`. Use Go's testing package and Vitest. Add regression coverage for changed behavior; no numeric coverage threshold is configured. Validate native integrations on the affected OS and visually check UI changes.

## Commit & Pull Request Guidelines

History mixes imperative subjects with `fix:` and `feat:` prefixes; use concise, descriptive subjects. Follow `CONTRIBUTING.md`: open or reference an existing issue, announce intent there, and keep PRs focused. Include the linked issue, behavior changes, validation results, and screenshots for visual changes.

## Security & Configuration

Read `docs/steam-guard.md` before changing authenticator workflows. Keep credentials, authenticator secrets, account data, and unredacted diagnostic logs out of commits and PR attachments.

## UI & Design Guidelines

### Text
- Delete all text the user can act without. Don't over-explain, especially with sublabels.
- Use words customers understand, with one term per concept on every surface. Don't leak codebase details or tech jargon into the UI.
- Put helpful but secondary explanations in tooltips, not directly on the page as sublabels or walls of text.
- Show each fact once per page.
- HTML inputs only need 1 label. Don't add a sublabel except when displaying an error code.
- Write plain, literal copy. No slogans, cute headings, or "X, not Y" phrasing.
- Buttons name the exact action ("Create X", not "Submit").
- No eyebrow labels, zero-padded numbering ("01", "02"), or all caps.
- Never join words with separator characters (`word · word`, `a | b`). Use a layout that fits the content.

### Less UI
- Be as minimal as reasonably possible. A page shouldn't feel busy or overwhelm the user with text or busy UI.
- Delete low-value data: unnecessary counts or timestamps, KPI tiles, and share bars, unless the user can act on them.
- Use the fewest borders possible, and never nest them.
- Never use a colored left border as an accent.
- Use a badge only for an exception the user must notice, never for the default case or plain metadata.
- Use color only for meaning.
- No glows, gradients, pulsing dots, or decorative icons.
- Never use `IconSparkles`. Pick an icon that matches the meaning.
- Hide a section that doesn't apply. Show an empty state with a CTA only when the user can add the missing data.

### Layout
- Use the proximity principle in all designs: related items sit close together, and larger gaps between groups give the page visual breaks.
- Put each control next to the thing it changes.
- Keep the main content above the fold on a 14-inch laptop, and check narrow widths.
- Give each view one dominant element.
- Use the shared page container. Inside it, use the available width before wrapping or truncating, and don't add extra max widths to text.
- Align items exactly, and give sibling controls the same size.
- No layout shift: reserve space for loading, hover, and selected states, and never change font weight on selection.

### Behavior
- Make the full row clickable, with a cue that is visible before hover.
- Show a summary first, and cap long lists with "Show more".
- Use one skeleton that matches the final layout. Never chain skeletons or flash an empty state while loading.
- Use one filled primary button per view.
- Never nest modals. Find or propose a different mechanism.
- Keep tabs and filters in the URL so views are shareable and survive a refresh.

### Consistency
- Reuse the existing component, and apply each change to all sibling pages.
- Keep pages simple but not bland, with one strong visual anchor.
- Show logos instead of words whenever possible for brands, dependencies, and integrations.
- Use monospace only for literal machine text (code, commands, IDs) and the existing button and badge themes. Dropdown and menu options use the body font.
- Draw charts with straight lines and square marks. Always show isolated points.

### Process
- For a large redesign, draw about 3 structurally different options in the design tool, then wait for a choice before coding.
- Study Mobbin or an alternative to find inspiration and best practices.
- Critique your own screen, then delete more, before showing it.
- When removing UI, clean up any obsolete plumbing and zombie code wherever necessary.

