import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { Link, useNavigate } from "react-router";
import { api, type TopicSummary, queries } from "../api";
import { Icon } from "../components/Icon";
import { Modal } from "../components/Modal";
import { toast } from "../components/Toast";
import { Badge, Button, cx, download, Field, fmt, formatBytes, Page, Pager, Query, SearchInput, Stat, Stats, submit, Table, Td, Th, Tr, useCluster, usePage } from "../components/ui";

export function Topics() {
  const { cluster, readOnly } = useCluster();
  const [creating, setCreating] = useState(false);
  const q = useQuery({ ...queries.topics(cluster), refetchInterval: 15_000 });

  return (
    <Page
      title="Topics"
      description="Browse, create and configure topics"
      actions={
        !readOnly && (
          <Button variant="primary" onClick={() => setCreating(true)}>
            New topic
          </Button>
        )
      }
    >
      <CreateTopic cluster={cluster} open={creating} onClose={() => setCreating(false)} />
      <Query q={q}>{(topics) => <TopicsView cluster={cluster} topics={topics} />}</Query>
    </Page>
  );
}

function TopicsView({ cluster, topics }: { cluster: string; topics: TopicSummary[] }) {
  const [search, setSearch] = useState("");
  const [internal, setInternal] = useState(false);

  const visible = useMemo(() => topics.filter((t) => internal || !t.internal), [topics, internal]);
  const rows = useMemo(() => {
    const needle = search.toLowerCase();
    return visible.filter((t) => t.name.toLowerCase().includes(needle));
  }, [visible, search]);

  const page = usePage(rows);
  const active = visible.filter((t) => t.messages > 0).length;
  const sized = visible.filter((t) => t.size !== undefined);
  const totalSize = sized.reduce((sum, t) => sum + (t.size ?? 0), 0);
  const unhealthy = visible.filter((t) => t.underReplicated > 0).length;

  return (
    <>
      <Stats>
        <Stat label="Total topics" value={fmt.format(visible.length)} />
        <Stat tone="ok" label="Active topics" value={fmt.format(active)} />
        <Stat tone="muted" label="Empty topics" value={fmt.format(visible.length - active)} />
        <Stat tone={unhealthy ? "bad" : "info"} label={unhealthy ? `Total data · ${unhealthy} under-replicated` : "Total data"} value={sized.length ? formatBytes(totalSize) : "—"} />
      </Stats>
      <Table
        toolbar={
          <>
            <SearchInput
              className="max-w-md"
              placeholder="Search topics…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                page.setPage(0);
              }}
              autoFocus
            />
            <label className="ml-auto text-sm">
              <input
                type="checkbox"
                checked={internal}
                onChange={(e) => {
                  setInternal(e.target.checked);
                  page.setPage(0);
                }}
              />
              Internal
            </label>
            <Button onClick={() => download(`${cluster}-topics.json`, rows)}>
              <Icon name="download" className="size-4" />
              Export
            </Button>
          </>
        }
        footer={<Pager {...page} noun="topics" />}
      >
        <thead>
          <tr>
            <Th>Name</Th>
            <Th num>Partitions</Th>
            <Th num>Replication</Th>
            <Th num>Messages</Th>
            <Th num>Size</Th>
            <Th>Health</Th>
          </tr>
        </thead>
        <tbody>
          {page.rows.map((t) => (
            <Tr key={t.name}>
              <Td className="max-w-md truncate">
                <span className="flex items-center gap-2">
                  <Link to={encodeURIComponent(t.name)}>{t.name}</Link>
                  {t.internal && <Badge>internal</Badge>}
                </span>
              </Td>
              <Td num>{t.partitions}</Td>
              <Td num>{t.replication}</Td>
              <Td num className={cx(t.messages === 0 && "text-zinc-500")}>
                {fmt.format(t.messages)}
              </Td>
              <Td num className={cx(!t.size && "text-zinc-500")}>
                {t.size === undefined ? "—" : formatBytes(t.size)}
              </Td>
              <Td>
                {t.underReplicated ? (
                  <Badge tone="bad">{t.underReplicated} under-replicated</Badge>
                ) : (
                  <span className="flex items-center gap-1.5 text-xs text-zinc-500">
                    <span className="size-1.5 rounded-full bg-emerald-500" />
                    Healthy
                  </span>
                )}
              </Td>
            </Tr>
          ))}
        </tbody>
      </Table>
    </>
  );
}

function CreateTopic({ cluster, open, onClose }: { cluster: string; open: boolean; onClose: () => void }) {
  const navigate = useNavigate();
  const client = useQueryClient();
  const [form, setForm] = useState({ name: "", partitions: 3, replication: 1 });
  const create = useMutation({
    mutationFn: () => api.createTopic(cluster, form),
    meta: { error: "Could not create topic" },
    onSuccess: (t) => {
      client.setQueryData(queries.topics(cluster).queryKey, (list) => list && [...list.filter((x) => x.name !== t.name), t].sort((a, b) => a.name.localeCompare(b.name)));
      client.invalidateQueries({ queryKey: queries.topics(cluster).queryKey });
      toast.success("Topic created", `${t.name} · ${t.partitions} partitions · replication ${t.replication}`);
      onClose();
      setForm({ name: "", partitions: 3, replication: 1 });
      navigate(encodeURIComponent(t.name));
    },
  });

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="New topic"
      description="Create a topic on this cluster."
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" type="submit" form="create-topic" disabled={create.isPending}>
            {create.isPending ? "Creating…" : "Create topic"}
          </Button>
        </>
      }
    >
      <form id="create-topic" className="flex flex-col gap-3" onSubmit={submit(create.mutate)}>
        <Field label="Name">
          <input autoFocus required placeholder="scada.telemetry" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Partitions">
            <input type="number" min={1} value={form.partitions} onChange={(e) => setForm({ ...form, partitions: +e.target.value })} />
          </Field>
          <Field label="Replication factor">
            <input type="number" min={1} value={form.replication} onChange={(e) => setForm({ ...form, replication: +e.target.value })} />
          </Field>
        </div>
      </form>
    </Modal>
  );
}
