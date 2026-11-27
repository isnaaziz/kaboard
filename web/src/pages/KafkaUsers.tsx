import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, type KafkaGrant, type KafkaPrincipal } from "../api";
import { Menu } from "../components/Menu";
import { Modal, useConfirm } from "../components/Modal";
import { PasswordInput } from "../components/PasswordInput";
import { Select, type Option } from "../components/Select";
import { toast } from "../components/Toast";
import { Badge, Button, Field, Note, Page, Query, submit, Table, Td, Th, Tr, useCluster } from "../components/ui";
import { Avatar } from "./Users";

const mechanisms: Option<string>[] = [
  { value: "SCRAM-SHA-512", label: "SCRAM-SHA-512" },
  { value: "SCRAM-SHA-256", label: "SCRAM-SHA-256" },
];

const presets = {
  read: { label: "Read only — consume", topic: ["READ", "DESCRIBE"] },
  write: { label: "Write only — produce", topic: ["WRITE", "DESCRIBE"] },
  readwrite: { label: "Read & write", topic: ["READ", "WRITE", "DESCRIBE"] },
} as const;
type Preset = keyof typeof presets;

export function KafkaUsers() {
  const { cluster } = useCluster();
  const client = useQueryClient();
  const confirm = useConfirm();
  const key = ["principals", cluster];
  const q = useQuery({ queryKey: key, queryFn: () => api.principals(cluster) });
  const [credential, setCredential] = useState<string | "new" | null>(null);
  const [granting, setGranting] = useState<string | null>(null);
  const refresh = () => client.invalidateQueries({ queryKey: key });

  const remove = useMutation({
    mutationFn: (user: string) => api.deletePrincipal(cluster, user),
    meta: { error: "Could not delete Kafka user" },
    onSuccess: (_, user) => {
      refresh();
      toast.success("Kafka user deleted", user);
    },
  });

  const revoke = useMutation({
    mutationFn: ({ user, grant }: { user: string; grant: KafkaGrant }) => api.removeGrant(cluster, user, grant),
    meta: { error: "Could not revoke access" },
    onSuccess: () => refresh(),
  });

  const confirmRemove = async (u: KafkaPrincipal) => {
    const ok = await confirm({
      title: "Delete Kafka user",
      message: (
        <>
          Delete <strong className="text-zinc-50">{u.name}</strong> and all of its ACLs? Applications using it lose access immediately.
        </>
      ),
      confirmLabel: "Delete user",
      danger: true,
    });
    if (ok) remove.mutate(u.name);
  };

  return (
    <Page
      title="Kafka Users"
      actions={
        <Button variant="primary" onClick={() => setCredential("new")}>
          Add Kafka user
        </Button>
      }
    >
      <p className="text-xs text-zinc-500">SASL/SCRAM users and ACLs on the brokers, for applications connecting to this cluster. Separate from Kaboard sign-in users.</p>
      <Query q={q}>
        {(data) => (
          <>
            {data.aclError && <Note tone="warn">ACLs unavailable ({data.aclError}). Enable an authorizer on the brokers — without it every authenticated user can access every topic.</Note>}
            <Table>
              <thead>
                <tr>
                  <Th>User</Th>
                  <Th>Mechanisms</Th>
                  <Th>Access</Th>
                  <Th />
                </tr>
              </thead>
              <tbody>
                {data.users.map((u) => (
                  <Tr key={u.name}>
                    <Td>
                      <span className="flex items-center gap-2.5">
                        <Avatar name={u.name} />
                        <span className="font-medium text-zinc-100">{u.name}</span>
                      </span>
                    </Td>
                    <Td>
                      <span className="flex flex-wrap gap-1">
                        {u.mechanisms.length ? u.mechanisms.map((m) => <Badge key={m}>{m}</Badge>) : <Badge tone="warn">no password</Badge>}
                      </span>
                    </Td>
                    <Td>
                      <ul className="flex flex-col gap-1 text-xs">
                        {u.grants.length === 0 && <li className="text-zinc-500">No ACLs</li>}
                        {u.grants.map((g) => (
                          <li key={`${g.resource}/${g.pattern}/${g.name}`} className="flex items-center gap-2">
                            <Badge tone="info">{g.resource}</Badge>
                            <span className="text-zinc-200">
                              {g.name}
                              {g.pattern === "prefixed" && "*"}
                            </span>
                            <span className="text-zinc-500">{g.operations.join(", ")}</span>
                            <button
                              type="button"
                              className="text-zinc-500 hover:text-rose-400"
                              aria-label={`Revoke ${g.resource} ${g.name}`}
                              disabled={revoke.isPending}
                              onClick={() => revoke.mutate({ user: u.name, grant: g })}
                            >
                              ×
                            </button>
                          </li>
                        ))}
                      </ul>
                    </Td>
                    <Td className="w-12">
                      <Menu
                        label={`${u.name} actions`}
                        items={[
                          { label: "Grant access", onSelect: () => setGranting(u.name) },
                          { label: "Set password", onSelect: () => setCredential(u.name) },
                          "divider",
                          { label: "Delete user", onSelect: () => confirmRemove(u), danger: true },
                        ]}
                      />
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </Table>
            <p className="text-xs text-zinc-500">{data.users.length} users</p>
          </>
        )}
      </Query>
      {credential && <CredentialForm cluster={cluster} user={credential === "new" ? null : credential} onDone={refresh} onClose={() => setCredential(null)} />}
      {granting && <GrantForm cluster={cluster} user={granting} onDone={refresh} onClose={() => setGranting(null)} />}
    </Page>
  );
}

function CredentialForm({ cluster, user, onDone, onClose }: { cluster: string; user: string | null; onDone: () => void; onClose: () => void }) {
  const [form, setForm] = useState({ name: user ?? "", password: "", mechanism: "SCRAM-SHA-512" });
  const save = useMutation({
    mutationFn: () => api.setCredential(cluster, form.name, { mechanism: form.mechanism, password: form.password }),
    meta: { error: "Could not save Kafka user" },
    onSuccess: () => {
      onDone();
      toast.success(user ? "Password updated" : "Kafka user created", `${form.name} · ${form.mechanism}`);
      onClose();
    },
  });

  return (
    <Modal
      open
      onClose={onClose}
      title={user ? `Set password for ${user}` : "Add Kafka user"}
      description="The application connects with these SASL/SCRAM credentials. Grant topic access afterwards."
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" type="submit" form="kafka-user-form" disabled={save.isPending}>
            {save.isPending ? "Saving…" : user ? "Save password" : "Create user"}
          </Button>
        </>
      }
    >
      <form id="kafka-user-form" className="flex flex-col gap-3" onSubmit={submit(save.mutate)}>
        <Field label="Username">
          <input
            autoFocus={!user}
            required
            disabled={!!user}
            pattern="[A-Za-z0-9._@+\-]{1,128}"
            autoComplete="off"
            placeholder="app2"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
          />
        </Field>
        <Field label="Password" hint="min 8 chars">
          <PasswordInput required minLength={8} autoComplete="new-password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
        </Field>
        <Field label="Mechanism">
          <Select value={form.mechanism} options={mechanisms} onChange={(mechanism) => setForm({ ...form, mechanism })} />
        </Field>
      </form>
    </Modal>
  );
}

function GrantForm({ cluster, user, onDone, onClose }: { cluster: string; user: string; onDone: () => void; onClose: () => void }) {
  const [form, setForm] = useState({ topic: "", topicPattern: "literal" as KafkaGrant["pattern"], preset: "read" as Preset, group: "", groupPattern: "prefixed" as KafkaGrant["pattern"] });
  const patterns: Option<KafkaGrant["pattern"]>[] = [
    { value: "literal", label: "Exact name" },
    { value: "prefixed", label: "Prefix" },
  ];
  const presetOptions = (Object.keys(presets) as Preset[]).map((p) => ({ value: p, label: presets[p].label }));
  const needsGroup = form.preset !== "write";

  const save = useMutation({
    mutationFn: async () => {
      await api.addGrant(cluster, user, { resource: "topic", name: form.topic, pattern: form.topicPattern, operations: [...presets[form.preset].topic] });
      // Consumers in a group also need READ on that group to join it and commit offsets.
      if (needsGroup && form.group) await api.addGrant(cluster, user, { resource: "group", name: form.group, pattern: form.groupPattern, operations: ["READ"] });
    },
    meta: { error: "Could not grant access" },
    onSuccess: () => {
      onDone();
      toast.success("Access granted", `${user} · ${form.topic}`);
      onClose();
    },
  });

  return (
    <Modal
      open
      onClose={onClose}
      size="md"
      title={`Grant access to ${user}`}
      description={`Creates ALLOW ACLs on the brokers for User:${user}.`}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" type="submit" form="grant-form" disabled={save.isPending}>
            {save.isPending ? "Granting…" : "Grant access"}
          </Button>
        </>
      }
    >
      <form id="grant-form" className="flex flex-col gap-4" onSubmit={submit(save.mutate)}>
        <div className="grid grid-cols-[1fr_140px] gap-3">
          <Field label="Topic" hint={form.topicPattern === "prefixed" ? "every topic starting with this" : undefined}>
            <input autoFocus required placeholder="integrasi." value={form.topic} onChange={(e) => setForm({ ...form, topic: e.target.value })} />
          </Field>
          <Field label="Match">
            <Select value={form.topicPattern} options={patterns} onChange={(topicPattern) => setForm({ ...form, topicPattern })} />
          </Field>
        </div>
        <Field label="Access">
          <Select value={form.preset} options={presetOptions} onChange={(preset) => setForm({ ...form, preset })} />
        </Field>
        {needsGroup && (
          <div className="grid grid-cols-[1fr_140px] gap-3">
            <Field label="Consumer group" hint="the group.id the app consumes with">
              <input placeholder="app2-" value={form.group} onChange={(e) => setForm({ ...form, group: e.target.value })} />
            </Field>
            <Field label="Match">
              <Select value={form.groupPattern} options={patterns} onChange={(groupPattern) => setForm({ ...form, groupPattern })} />
            </Field>
          </div>
        )}
      </form>
    </Modal>
  );
}
