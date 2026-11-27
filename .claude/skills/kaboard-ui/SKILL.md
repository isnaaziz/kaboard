---
name: kaboard-ui
description: Design system and layout rules for the Kaboard web UI (web/src). Use whenever adding or changing any page, component, modal, table, form, icon, color or layout in the Kaboard frontend, even for a small tweak like a new button or badge, so every screen stays visually consistent in both light and dark themes.
---

# Kaboard UI

React 19 + Tailwind v4 + react-query + react-router. No UI library and no icon library. Keep it that way: never add a frontend dependency for styling, icons or components.

## Layout (App.tsx `Shell`)

```
┌─────────────────┬────────────────────────────────────────────────┐
│ ◆ Kaboard       │ [cluster ▾]  Section  role  read-only      ◐ 👤 │  top bar, h-16
│   Kafka monitor ├────────────────────────────────────────────────┤
│                 │ [icon] Page title                    [actions] │
│ ⌂ Overview      │        description                             │
│ ≡ Topics        │ ┌ KPI ┐ ┌ KPI ┐ ┌ KPI ┐ ┌ KPI ┐  icon+value+spark│
│ ☺ Consumers     │ ┌──────────────────────────────────────────┐   │
│ ▤ Brokers       │ │ 🔍 search…        [filter ▾] [Export]    │   │
│ ⛨ Kafka Users   │ │ table rows                               │   │
│ WORKSPACE       │ │ Showing 1–20 of N          ‹ 1 2 3 ›     │   │
│ ⏚ Connections   │ └──────────────────────────────────────────┘   │
│ ┌ ● healthy ──┐ │                                                │
│ └ sparkline  ─┘ │                                                │
└─────────────────┴────────────────────────────────────────────────┘
```

- The sidebar is `240px` wide. Each `SideLink` is an `Icon` plus a label in a row. The active item is a light tint, never a solid fill: `bg-indigo-500/10 text-indigo-300` plus a 2px indigo bar on the left; idle items are `text-zinc-400 hover:bg-zinc-800/60`. Cluster pages come first (Overview=health, Topics, Consumers, Brokers, Kafka Users for cluster admins), then a mono uppercase `WORKSPACE` label with the global pages, then `ClusterCard` (health dot, broker count, produce sparkline) pinned to the bottom.
- The top bar holds the cluster `Select`, the current section name, role and read-only `Badge`s, `ThemeToggle` and the account `Menu`. Nothing page-specific goes there.
- Every page uses `Page` with a title and a one-line `description`. No icon tile in page headers: icons are reserved for the sidebar, buttons and inputs, so screens stay calm. Page-level actions (create, refresh) sit on the right of the header.
- List pages follow the Consumer Groups pattern (`pages/Groups.tsx`):
  - a KPI row of `Stat`s: mono uppercase label with a tone dot, big value, optional `trend` sparkline. No icons in stats. `tone` colors the dot and sparkline; the value turns red only for `bad`;
  - a single `Table` card with a `toolbar` (`SearchInput`, filter `Select`s, an Export `Button` using `download`);
  - a `footer` holding `Pager`, fed by `usePage(rows)`. Reset to page 0 when a filter changes.
- Show numeric severity with color via `Tone` plus a small bar, as the lag column does. Never invent units: lag is messages, not bytes.
- New cluster page: add the `Route` under `c/:cluster`, a `SideLink` and a `sections` label in App.tsx. Gate admin-only items with `roleFor(cluster) === "admin"`, and admin-only global pages with `<AdminOnly>`.

## Colors: the hard rule

The light theme works by remapping the Tailwind `zinc`, `indigo`, `emerald`, `rose`, `amber`, `sky` and `fuchsia` variables in `styles.css`. So:

- Only use those palettes. Neutrals are `zinc`, the accent is `indigo`, and status colors are `emerald` (ok), `amber` (warn), `rose` (bad), plus `indigo` (info). Never use `white`, `black`, `gray`, `slate`, `blue` and so on, or hex values, for UI chrome. The only exception is text on a solid button (`text-white`).
- Status color goes through `Tone` (`ok | warn | bad | muted | info`) via `Badge`, `Note`, `Stat tone` or `textTone`. Never hand-pick status colors.
- Surfaces, from back to front: `bg-zinc-950` (app) → `bg-zinc-900/40` (rail, top bar, cards) → `bg-zinc-900` (table header, inputs) → `bg-zinc-800` (hover, pressed). Borders are `border-zinc-800`, and `border-zinc-800/60` for row dividers.
- Chart series colors are the `--series-*` CSS variables.
- Dark mode is a soft blue-gray, not pure black: `:root` in `styles.css` remaps `zinc` (and the bright `indigo` steps) to lower-contrast values, mirroring how `[data-theme="light"]` remaps them. Tune the palette there, never per component.
- Glow is a signal, not decoration. Clickable cards use the shared `glow` class (indigo border plus a soft ring on hover). `Stat` glows red or amber only for `bad` or `warn`. So use `warn` only for real warnings, and `muted` for neutral counts like empty topics or groups. Never make static cards glow on hover.
- Calm by default, loud only on problems. Links inside tables render as neutral `zinc-100` text and turn indigo on hover (set once on `Table`). A healthy state is a small emerald dot with muted text; colored `Badge`s are for states that need attention (under-replicated, offline, errors). Dim zero or empty values with `text-zinc-500`.

## Building blocks (components/ui.tsx and siblings)

Always reuse these. Don't restyle raw elements inline.

| Need | Use |
|---|---|
| Page wrapper with title and right-side actions | `Page` |
| KPI row | `Stats` + `Stat` (`tone`, `trend`) |
| Data list | `Table` (`toolbar`, `footer`), `Th` (`num` for numbers), `Tr`, `Td` (`num`, `dense`) |
| Search box | `SearchInput` |
| Pagination | `usePage(rows)` + `Pager` |
| Mini trend | `Sparkline` (color via text class) |
| Grouped block with a heading | `Section`, `Card` |
| Buttons and links styled as buttons | `Button` / `ButtonLink` with `variant` `default | primary | danger | link` |
| Status pill | `Badge tone=…` |
| Inline status text | `Note tone=…` |
| Error box | `Alert` |
| Loading and error states for a query | `Query q={q}` |
| Form field with label and hint | `Field` |
| Dropdown | `Select` + `Option<T>[]` |
| Row action menu (three dots) | `Menu items=[…]` |
| Dialog | `Modal` with `footer` buttons; the form uses `id` and the submit button uses `form=id` |
| Confirming a destructive action | `useConfirm()` with `danger: true` |
| Feedback after a mutation | `toast.success(title, detail)`, plus `meta: { error: "Could not …" }` on the mutation |
| Password input | `PasswordInput` |
| Icon | `Icon name=…` (components/Icon.tsx) |
| Tabs | `Tabs` |
| Numbers, bytes, times | `fmt`, `formatBytes`, `formatTime` |

## Icons

Inline SVG in `components/Icon.tsx`: 24×24 viewBox, stroke only (`stroke-[1.75]`, round caps and joins), one path string per name. To add an icon, add one entry to `paths`. Default size is `size-5`; use `size-4` inline with text.

## Type and spacing

- One font everywhere: Geist, bundled offline in `src/assets/fonts` (OFL). Never load fonts from a CDN and never introduce a second family; `font-mono` is mapped to Geist too, so existing `font-mono` classes render in Geist. Align numbers with `tabular-nums`, not a monospace font. Base is `text-sm font-medium`. Page title `text-xl font-semibold tracking-tight text-zinc-50`. Section headings `text-xs font-semibold tracking-wider uppercase text-zinc-500`. Secondary text `text-xs text-zinc-500`.
- Numbers use `tabular-nums`, right-aligned in tables.
- Page padding `p-6`, vertical rhythm `gap-4`, form fields `gap-3`. Radius: `rounded-md` for controls, `rounded-lg` for tables, cards and stats, `rounded-xl` for modals.
- Keep tables dense (`px-3 py-2`). This is an ops tool, so favor information density over whitespace.

## Behavior conventions

- Every query is defined once in `queries` in `web/src/api.ts` with `queryOptions` (key, fn and default `staleTime`/`retry`). Pages call `useQuery(queries.x(...))`, or `useQuery({ ...queries.x(...), refetchInterval })` for page-specific polling. Invalidate, remove or set cache with `queries.x(...).queryKey`. Never write a raw key array in a page.
- After a create or delete succeeds, update the list cache at once with `client.setQueryData(queries.x(...).queryKey, …)`, then `invalidateQueries` so the server confirms it.
- Pages are lazy-loaded with the `page()` helper in `App.tsx`. Add new pages there, not as static imports. Only `Login` is eager. Shared pieces that the shell needs (like `Avatar`) live in `components/`, never in a page file, or that page loses its own chunk.

- Mutations: `useMutation` → `invalidateQueries` on the matching key → toast → close modal.
- Disable mutating controls when `useCluster().readOnly` (or `canAdmin` for admin-only actions) is false. The server also enforces this, so the UI is only a convenience.
- Copy is English, sentence case, and short. Destructive confirmations say what is lost.
- Check both themes after a visual change. Light mode breaks first when an unmapped color slips in.
