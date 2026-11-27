import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { Link } from "react-router";
import { type GroupSummary, queries } from "../api";
import { Icon } from "../components/Icon";
import { Select } from "../components/Select";
import {
  Badge,
  Button,
  cx,
  download,
  fmt,
  Page,
  Pager,
  Query,
  SearchInput,
  Stat,
  Stats,
  stateTone,
  Table,
  Td,
  textTone,
  Th,
  Tr,
  usePage,
  useCluster,
  type Tone,
} from "../components/ui";

const lagTone = (lag: number): Tone =>
  lag === 0 ? "muted" : lag < 1_000 ? "ok" : lag < 100_000 ? "warn" : "bad";

const barTone: Record<Tone, string> = {
  muted: "bg-zinc-600",
  ok: "bg-emerald-500",
  warn: "bg-amber-500",
  bad: "bg-rose-500",
  info: "bg-indigo-500",
};

export function Groups() {
  const { cluster } = useCluster();
  const q = useQuery({ ...queries.groups(cluster), refetchInterval: 10_000 });
  const health = useQuery({ ...queries.health(cluster), refetchInterval: 10_000, retry: false });

  return (
    <Page
      title="Consumer Groups"
      description="Monitor and manage consumer groups in real time"
      actions={
        <Button
          variant="primary"
          aria-label="Refresh"
          onClick={() => q.refetch()}
          disabled={q.isFetching}
        >
          <Icon
            name="refresh"
            className={cx("size-4", q.isFetching && "animate-spin")}
          />
        </Button>
      }
    >
      <Query q={q}>
        {(groups) => (
          <GroupsView
            cluster={cluster}
            groups={groups}
            lagTrend={health.data?.series.map((p) => p.lag)}
          />
        )}
      </Query>
    </Page>
  );
}

function GroupsView({
  cluster,
  groups,
  lagTrend,
}: {
  cluster: string;
  groups: GroupSummary[];
  lagTrend?: number[];
}) {
  const [search, setSearch] = useState("");
  const [state, setState] = useState("");
  const states = useMemo(
    () => [...new Set(groups.map((g) => g.state))].sort(),
    [groups],
  );

  const rows = useMemo(() => {
    const needle = search.toLowerCase();
    return groups.filter(
      (g) =>
        (!state || g.state === state) &&
        (g.name.toLowerCase().includes(needle) ||
          g.topics.some((t) => t.toLowerCase().includes(needle))),
    );
  }, [groups, search, state]);

  const page = usePage(rows);
  const totalLag = groups.reduce((sum, g) => sum + g.lag, 0);
  const maxLog = Math.log10(Math.max(10, ...rows.map((g) => g.lag)));

  return (
    <>
      <Stats>
        <Stat
          label="Total groups"
          value={fmt.format(groups.length)}
        />
        <Stat
          tone="ok"
          label="Active groups"
          value={fmt.format(groups.filter((g) => g.state === "Stable").length)}
        />
        <Stat
          tone="muted"
          label="Empty groups"
          value={fmt.format(groups.filter((g) => g.state === "Empty").length)}
        />
        <Stat
          tone={lagTone(totalLag)}
          label="Total lag (messages)"
          value={fmt.format(totalLag)}
          trend={lagTrend}
        />
      </Stats>
      <Table
        toolbar={
          <>
            <SearchInput
              className="max-w-md"
              placeholder="Search group or topic…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                page.setPage(0);
              }}
              autoFocus
            />
            <Select
              className="ml-auto w-40"
              aria-label="State"
              value={state}
              options={[
                { value: "", label: "All states" },
                ...states.map((s) => ({ value: s, label: s })),
              ]}
              onChange={(s) => {
                setState(s);
                page.setPage(0);
              }}
            />
            <Button
              onClick={() => download(`${cluster}-consumer-groups.json`, rows)}
            >
              <Icon name="download" className="size-4" />
              Export
            </Button>
          </>
        }
        footer={<Pager {...page} noun="consumer groups" />}
      >
        <thead>
          <tr>
            <Th>Group</Th>
            <Th>State</Th>
            <Th num>Members</Th>
            <Th>Topics</Th>
            <Th num>Lag</Th>
          </tr>
        </thead>
        <tbody>
          {page.rows.map((g) => {
            const tone = lagTone(g.lag);
            return (
              <Tr key={g.name}>
                <Td className="max-w-xs truncate">
                  <Link to={encodeURIComponent(g.name)}>{g.name}</Link>
                </Td>
                <Td>
                  <Badge tone={stateTone(g.state)}>{g.state}</Badge>
                </Td>
                <Td num>{g.members}</Td>
                <Td
                  className="max-w-md truncate text-xs text-zinc-400"
                  title={g.topics.join(", ")}
                >
                  {g.topics.join(", ")}
                </Td>
                <Td num className="w-56">
                  <span className="flex items-center justify-end gap-3">
                    <span className={cx("tabular-nums", textTone[tone])}>
                      {fmt.format(g.lag)}
                    </span>
                    <span className="h-1.5 w-24 overflow-hidden rounded-full bg-zinc-800">
                      <span
                        className={cx(
                          "block h-full rounded-full",
                          barTone[tone],
                        )}
                        style={{
                          width: `${g.lag ? Math.max(4, (Math.log10(g.lag + 1) / maxLog) * 100) : 0}%`,
                        }}
                      />
                    </span>
                  </span>
                </Td>
              </Tr>
            );
          })}
        </tbody>
      </Table>
    </>
  );
}
