import { useQuery, useQueryClient } from "@tanstack/react-query";
import { lazy, Suspense, useEffect, useState, type ComponentType, type ReactNode } from "react";
import { BrowserRouter, Link, Navigate, NavLink, Outlet, Route, Routes, useLocation, useNavigate, useParams } from "react-router";
import { onUnauthorized, queries } from "./api";
import { AuthProvider, useAuth } from "./auth";
import { ChangePassword } from "./components/ChangePassword";
import { Icon, type IconName } from "./components/Icon";
import { Menu } from "./components/Menu";
import { appVersion, buildLabel } from "./components/BuildInfo";
import { Sparkline } from "./components/Sparkline";
import { options, Select } from "./components/Select";
import { Alert, Badge, cx } from "./components/ui";
import { Avatar } from "./components/Avatar";
import { Login } from "./pages/Login";
import { ThemeToggle } from "./theme";
import { Logo } from "./components/Logo";

const page = <K extends string>(load: () => Promise<Record<K, ComponentType>>, name: K) => lazy(() => load().then((m) => ({ default: m[name] })));

const About = page(() => import("./pages/About"), "About");
const Audit = page(() => import("./pages/Audit"), "Audit");
const Brokers = page(() => import("./pages/Brokers"), "Brokers");
const ClusterForm = page(() => import("./pages/ClusterForm"), "ClusterForm");
const Clusters = page(() => import("./pages/Clusters"), "Clusters");
const GroupView = page(() => import("./pages/GroupView"), "GroupView");
const Groups = page(() => import("./pages/Groups"), "Groups");
const Health = page(() => import("./pages/Health"), "Health");
const KafkaUsers = page(() => import("./pages/KafkaUsers"), "KafkaUsers");
const Topics = page(() => import("./pages/Topics"), "Topics");
const TopicView = page(() => import("./pages/TopicView"), "TopicView");
const Users = page(() => import("./pages/Users"), "Users");

export function App() {
  return (
    <AuthGate>
      <BrowserRouter>
        <Routes>
          <Route index element={<Home />} />
          <Route element={<Shell />}>
            <Route path="about" element={<About />} />
            <Route path="clusters" element={<Clusters />} />
            <Route path="clusters/new" element={<AdminOnly><ClusterForm /></AdminOnly>} />
            <Route path="clusters/:name/edit" element={<AdminOnly><ClusterForm /></AdminOnly>} />
            <Route path="users" element={<AdminOnly><Users /></AdminOnly>} />
            <Route path="audit" element={<AdminOnly><Audit /></AdminOnly>} />
            <Route path="c/:cluster">
              <Route index element={<Navigate to="topics" replace />} />
              <Route path="topics" element={<Topics />} />
              <Route path="topics/:topic" element={<TopicView />} />
              <Route path="groups" element={<Groups />} />
              <Route path="groups/:group" element={<GroupView />} />
              <Route path="brokers" element={<Brokers />} />
              <Route path="health" element={<Health />} />
              <Route path="principals" element={<KafkaUsers />} />
            </Route>
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthGate>
  );
}

function AuthGate({ children }: { children: ReactNode }) {
  const client = useQueryClient();
  const q = useQuery(queries.auth());

  useEffect(() => onUnauthorized(() => client.setQueryData(queries.auth().queryKey, (s) => ({ setupRequired: s?.setupRequired ?? false }))), [client]);

  if (q.error)
    return (
      <div className="grid min-h-screen place-items-center p-6">
        <Alert>{q.error.message}</Alert>
      </div>
    );
  if (!q.data) return null;
  if (q.data.setupRequired) return <Login mode="setup" />;
  if (!q.data.user) return <Login mode="login" />;
  return <AuthProvider user={q.data.user}>{children}</AuthProvider>;
}

function AdminOnly({ children }: { children: ReactNode }) {
  const { isAdmin } = useAuth();
  return isAdmin ? children : <Navigate to="/" replace />;
}

function Home() {
  const clusters = useQuery(queries.clusters());
  if (clusters.error)
    return (
      <div className="p-6">
        <Alert>{clusters.error.message}</Alert>
      </div>
    );
  if (!clusters.data) return null;
  const first = clusters.data[0];
  return <Navigate to={first ? `/c/${encodeURIComponent(first.name)}/topics` : "/clusters"} replace />;
}

const sections: Record<string, string> = {
  health: "Overview",
  topics: "Topics",
  groups: "Consumer Groups",
  brokers: "Brokers",
  principals: "Kafka Users",
  clusters: "Connections",
  users: "Users",
  audit: "Audit log",
  about: "About",
};

function SideLink({ to, icon, label, end }: { to: string; icon: IconName; label: string; end?: boolean }) {
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        cx(
          "relative flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition",
          isActive
            ? "bg-indigo-500/10 font-semibold text-indigo-300! before:absolute before:inset-y-2 before:left-0 before:w-0.5 before:rounded-full before:bg-indigo-500"
            : "text-zinc-400! hover:bg-zinc-800/60 hover:text-zinc-100!",
        )
      }
    >
      <Icon name={icon} className="size-[18px] stroke-[1.5]" />
      {label}
    </NavLink>
  );
}

const healthDot = { good: "bg-emerald-500", warning: "bg-amber-500", critical: "bg-rose-500" };
const healthLabel = { good: "Cluster healthy", warning: "Needs attention", critical: "Cluster critical" };

function ClusterCard({ cluster, brokers }: { cluster: string; brokers: string[] }) {
  const q = useQuery({ ...queries.health(cluster), refetchInterval: 10_000, retry: false });
  const h = q.data;
  return (
    <div className="flex flex-col gap-2 rounded-xl border border-zinc-800 bg-zinc-900/60 p-3">
      <span className="flex items-center gap-2 text-sm font-semibold text-zinc-100">
        <span className={cx("size-2.5 rounded-full", h ? healthDot[h.status] : "bg-zinc-600")} />
        {h ? healthLabel[h.status] : "Checking…"}
      </span>
      <span className="truncate text-[11px] text-zinc-500 tabular-nums" title={brokers.join(", ")}>
        {h ? `${h.brokers} brokers` : `${brokers.length} brokers`} · {brokers[0]}
      </span>
      {h && <Sparkline values={h.series.map((p) => p.produced)} className="h-8 w-full text-indigo-400" />}
    </div>
  );
}

function Shell() {
  const { cluster } = useParams();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const { isAdmin, roleFor } = useAuth();
  const clusters = useQuery(queries.clusters());
  const info = clusters.data?.find((c) => c.name === cluster);
  const base = cluster ? `/c/${encodeURIComponent(cluster)}` : "";
  const parts = pathname.split("/").filter(Boolean);
  const section = sections[(cluster ? parts[2] : parts[0]) ?? ""];

  return (
    <div className="grid h-screen grid-cols-[240px_1fr] grid-rows-[64px_1fr]">
      <aside className="row-span-2 flex min-h-0 flex-col gap-6 overflow-y-auto border-r border-zinc-800 bg-zinc-900/40 px-3 py-5">
        <Link to="/" className="flex items-center gap-3 px-2 text-zinc-50!">
          <Logo className="size-9" />
          <span className="flex flex-col leading-tight">
            <span className="text-base font-bold tracking-tight">Kaboard</span>
            <span className="text-xs text-zinc-500">Kafka monitor</span>
          </span>
        </Link>
        {cluster && (
          <nav className="flex flex-col gap-1">
            <SideLink to={`${base}/health`} icon="overview" label="Overview" />
            <SideLink to={`${base}/topics`} icon="topics" label="Topics" />
            <SideLink to={`${base}/groups`} icon="groups" label="Consumers" />
            <SideLink to={`${base}/brokers`} icon="brokers" label="Brokers" />
            {roleFor(cluster) === "admin" && <SideLink to={`${base}/principals`} icon="shield" label="Kafka Users" />}
          </nav>
        )}
        <nav className="flex flex-col gap-1">
          <span className="px-3 pb-1 font-mono text-[10px] tracking-widest text-zinc-600 uppercase">Workspace</span>
          <SideLink to="/clusters" end icon="plug" label="Connections" />
          {isAdmin && (
            <>
              <SideLink to="/users" icon="user" label="Users" />
              <SideLink to="/audit" icon="audit" label="Audit log" />
            </>
          )}
          <SideLink to="/about" icon="info" label="About" />
        </nav>
        <div className="mt-auto flex flex-col gap-3">
          {cluster && info && <ClusterCard cluster={cluster} brokers={info.brokers} />}
          <Link to="/about" className="px-2 text-[11px] text-zinc-600! tabular-nums hover:text-zinc-400!" title={buildLabel}>
            Kaboard {appVersion}
          </Link>
        </div>
      </aside>
      <header className="flex min-w-0 items-center gap-4 border-b border-zinc-800 bg-zinc-900/40 px-6">
        <Select
          className="w-56"
          aria-label="Cluster"
          value={cluster ?? ""}
          placeholder="Select cluster…"
          options={options(clusters.data?.map((c) => c.name) ?? [])}
          onChange={(name) => navigate(`/c/${encodeURIComponent(name)}/topics`)}
        />
        {section && <span className="truncate text-base font-semibold text-zinc-100">{section}</span>}
        {cluster && (
          <span className="flex gap-1.5">
            <Badge tone="info">{roleFor(cluster)}</Badge>
            {info?.readOnly && <Badge tone="warn">read-only</Badge>}
          </span>
        )}
        <span className="ml-auto flex items-center gap-3">
          <ThemeToggle className="w-28" />
          <Account />
        </span>
      </header>
      <main className="min-w-0 overflow-auto">
        <Suspense fallback={<p className="p-6 text-zinc-500">Loading…</p>}>
          <Outlet key={cluster} />
        </Suspense>
      </main>
    </div>
  );
}

function Account() {
  const { user, logout } = useAuth();
  const [changing, setChanging] = useState(false);
  return (
    <>
      <Menu
        label="Account"
        header={
          <div className="flex flex-col">
            <span className="truncate font-semibold text-zinc-50">{user.username}</span>
            <span className="text-xs text-zinc-500 capitalize">{user.role}</span>
          </div>
        }
        items={[
          { label: "Change password", icon: "key", onSelect: () => setChanging(true) },
          { label: "Sign out", icon: "logout", onSelect: logout, danger: true },
        ]}
      >
        <Avatar name={user.username} />
      </Menu>
      <ChangePassword open={changing} onClose={() => setChanging(false)} />
    </>
  );
}
