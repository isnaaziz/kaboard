import { useId, useSyncExternalStore } from "react";
import { Icon, type IconName } from "./Icon";
import { Logo } from "./Logo";
import { cx } from "./ui";

type Node = { label: string; icon: IconName };

const producers: Node[] = [
  { label: "Order service", icon: "topics" },
  { label: "IoT gateway", icon: "health" },
  { label: "CDC connector", icon: "plug" },
  { label: "Payments", icon: "shield" },
];

const consumers: Node[] = [
  { label: "Analytics", icon: "overview" },
  { label: "Alerting", icon: "info" },
  { label: "Data lake", icon: "brokers" },
  { label: "Search index", icon: "search" },
];

const width = 1000;
const height = 600;
const center = { x: 500, y: 300 };
const radius = 110;
const rows = [150, 250, 350, 450];

const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
const subscribe = (fn: () => void) => {
  motion.addEventListener("change", fn);
  return () => motion.removeEventListener("change", fn);
};

function wire(side: -1 | 1, y: number) {
  const dy = (y - center.y) * 0.55;
  const ex = center.x + side * Math.sqrt(radius * radius - dy * dy);
  const ey = center.y + dy;
  const sx = center.x + side * 200;
  const mx = (sx + ex) / 2;
  return side < 0 ? `M${sx},${y} C${mx},${y} ${mx},${ey} ${ex},${ey}` : `M${ex},${ey} C${mx},${ey} ${mx},${y} ${sx},${y}`;
}

export function StreamDiagram() {
  const id = useId();
  const reduced = useSyncExternalStore(subscribe, () => motion.matches);

  return (
    <div className="relative aspect-5/3 w-full">
      <svg viewBox={`0 0 ${width} ${height}`} className="absolute inset-0 size-full" aria-hidden="true">
        <defs>
          <radialGradient id={`${id}-glow`}>
            <stop offset="0" stopColor="currentColor" stopOpacity="0.25" />
            <stop offset="1" stopColor="currentColor" stopOpacity="0" />
          </radialGradient>
        </defs>
        {rows.map((y, i) => (
          <g key={y}>
            <path id={`${id}-in-${i}`} d={wire(-1, y)} fill="none" className="stroke-zinc-700" strokeWidth="1.25" />
            <path id={`${id}-out-${i}`} d={wire(1, y)} fill="none" className="stroke-zinc-700" strokeWidth="1.25" />
          </g>
        ))}
        <circle cx={center.x} cy={center.y} r={radius * 2} fill={`url(#${id}-glow)`} className="text-indigo-500" />
        <g className="origin-center transform-fill motion-safe:animate-[spin_60s_linear_infinite]">
          <circle cx={center.x} cy={center.y} r={radius + 40} fill="none" className="stroke-zinc-700" strokeDasharray="2 8" strokeWidth="1.5" />
          {[0, 90, 180, 270].map((deg) => (
            <circle key={deg} cx={center.x + (radius + 40) * Math.cos((deg * Math.PI) / 180)} cy={center.y + (radius + 40) * Math.sin((deg * Math.PI) / 180)} r="3" className="fill-zinc-500" />
          ))}
        </g>
        <circle cx={center.x} cy={center.y} r={radius} className="fill-zinc-950 stroke-indigo-500/60" strokeWidth="1.5" />
        {!reduced &&
          rows.map((_, i) => (
            <g key={i}>
              <circle r="4" className="fill-indigo-400">
                <animateMotion dur="2.4s" begin={`${i * 0.6}s`} repeatCount="indefinite">
                  <mpath href={`#${id}-in-${i}`} />
                </animateMotion>
              </circle>
              <circle r="4" className="fill-emerald-400">
                <animateMotion dur="2.4s" begin={`${1.2 + i * 0.6}s`} repeatCount="indefinite">
                  <mpath href={`#${id}-out-${i}`} />
                </animateMotion>
              </circle>
            </g>
          ))}
      </svg>

      <span className="absolute top-1/2 left-1/2 aspect-square w-[22%] -translate-x-1/2 -translate-y-1/2" aria-hidden="true">
        <span className="absolute inset-0 rounded-full border-2 border-indigo-500/60 motion-safe:animate-ripple" />
        <span className="absolute inset-0 rounded-full border border-indigo-500/40 [animation-delay:220ms] motion-safe:animate-ripple" />
      </span>
      <div className="absolute top-1/2 left-1/2 flex -translate-x-1/2 -translate-y-1/2 flex-col items-center gap-2">
        <Logo className="size-14 drop-shadow-xl drop-shadow-indigo-500/50 motion-safe:animate-heartbeat" />
        <span className="font-mono text-[10px] tracking-[0.2em] text-zinc-400 uppercase">Kafka cluster</span>
      </div>

      <span className="absolute top-[12%] left-0 font-mono text-[11px] tracking-widest text-zinc-500 uppercase">Producers</span>
      <span className="absolute top-[12%] right-0 font-mono text-[11px] tracking-widest text-zinc-500 uppercase">Consumers</span>
      {producers.map((n, i) => (
        <Pill key={n.label} node={n} side="left" y={rows[i]} />
      ))}
      {consumers.map((n, i) => (
        <Pill key={n.label} node={n} side="right" y={rows[i]} />
      ))}
    </div>
  );
}

function Pill({ node, side, y }: { node: Node; side: "left" | "right"; y: number }) {
  const edge = `${((center.x - 200) / width) * 100}%`;
  return (
    <span
      className={cx(
        "absolute flex -translate-y-1/2 items-center gap-2 rounded-full border border-zinc-800 bg-zinc-900/80 py-1.5 text-sm whitespace-nowrap text-zinc-200 shadow-sm backdrop-blur",
        side === "left" ? "flex-row pr-4 pl-1.5" : "flex-row-reverse pr-1.5 pl-4",
      )}
      style={{ top: `${(y / height) * 100}%`, [side === "left" ? "right" : "left"]: `calc(100% - ${edge})` }}
    >
      <span className={cx("grid size-7 place-items-center rounded-full", side === "left" ? "bg-indigo-500/15 text-indigo-300" : "bg-emerald-500/15 text-emerald-400")}>
        <Icon name={node.icon} className="size-4" />
      </span>
      {node.label}
    </span>
  );
}
