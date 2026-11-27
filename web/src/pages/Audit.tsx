import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { type AuditEntry, queries } from "../api";
import { Badge, cx, Page, Pager, Query, SearchInput, Table, Td, Th, Tr, usePage } from "../components/ui";

const timeFmt = new Intl.DateTimeFormat(undefined, { dateStyle: "short", timeStyle: "medium" });

export function Audit() {
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");

  useEffect(() => {
    const t = window.setTimeout(() => setQuery(search), 300);
    return () => window.clearTimeout(t);
  }, [search]);

  const q = useQuery({ ...queries.audit(query), refetchInterval: 10_000, placeholderData: (prev) => prev });

  return (
    <Page title="Audit log" description="Every change made through Kaboard">
      <Query q={q}>
        {(entries) => (
          <AuditTable
            entries={entries}
            loading={q.isFetching && q.isPlaceholderData}
            search={search}
            onSearch={setSearch}
          />
        )}
      </Query>
    </Page>
  );
}

function AuditTable({ entries, loading, search, onSearch }: { entries: AuditEntry[]; loading: boolean; search: string; onSearch: (s: string) => void }) {
  const page = usePage(entries);

  return (
    <div className={cx("transition-opacity", loading && "opacity-60")}>
      <Table
        toolbar={
          <SearchInput
            className="max-w-md"
            placeholder="Search user, action, cluster, target, IP…"
            value={search}
            onChange={(e) => {
              onSearch(e.target.value);
              page.setPage(0);
            }}
            autoFocus
          />
        }
        footer={<Pager {...page} noun="entries" />}
      >
        <thead>
          <tr>
            <Th>Time</Th>
            <Th>User</Th>
            <Th>Action</Th>
            <Th>Cluster</Th>
            <Th>Target</Th>
            <Th>Detail</Th>
            <Th>Result</Th>
            <Th>IP</Th>
          </tr>
        </thead>
        <tbody>
          {entries.length === 0 && (
            <tr>
              <Td colSpan={8} className="text-zinc-500">
                No entries
              </Td>
            </tr>
          )}
          {page.rows.map((e, i) => (
            <Tr key={`${e.time}-${i}`}>
              <Td dense className="whitespace-nowrap text-zinc-400">
                {timeFmt.format(new Date(e.time))}
              </Td>
              <Td className="font-medium text-zinc-100">{e.user || "—"}</Td>
              <Td>{e.action}</Td>
              <Td className="text-zinc-400">{e.cluster || "—"}</Td>
              <Td className="max-w-48 truncate text-zinc-300" title={e.target}>
                {e.target || "—"}
              </Td>
              <Td className="max-w-80 truncate text-xs text-zinc-500" title={e.detail}>
                {e.detail || "—"}
              </Td>
              <Td>{e.status < 400 ? <Badge tone="ok">✓ {e.status}</Badge> : <Badge tone="bad">✕ {e.status}</Badge>}</Td>
              <Td dense className="text-zinc-500">
                {e.ip}
              </Td>
            </Tr>
          ))}
        </tbody>
      </Table>
    </div>
  );
}
