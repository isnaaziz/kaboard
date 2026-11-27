export function Avatar({ name }: { name: string }) {
  return <span className="grid size-7 shrink-0 place-items-center rounded-full bg-indigo-500/20 text-xs font-semibold text-indigo-200 uppercase">{name.slice(0, 2)}</span>;
}
