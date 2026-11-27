import { useCallback, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Icon, type IconName } from "./Icon";
import { usePopover } from "./popover";
import { cx } from "./ui";

export type MenuItem = { label: ReactNode; onSelect: () => void; icon?: IconName; danger?: boolean; disabled?: boolean } | "divider";

type Props = { items: MenuItem[]; label?: string; placement?: "auto" | "top"; header?: ReactNode; children?: ReactNode };

export function Menu({ items, label = "Actions", placement = "auto", header, children }: Props) {
  const [open, setOpen] = useState(false);
  const close = useCallback(() => setOpen(false), []);
  const { anchor, panel, style } = usePopover<HTMLButtonElement, HTMLDivElement>(open, close, { align: "right", placement });

  return (
    <>
      <button
        ref={anchor}
        type="button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className={cx(
          "cursor-pointer text-zinc-400 transition hover:text-zinc-100",
          children ? "flex rounded-full p-0.5 ring-2 ring-transparent hover:ring-zinc-700" : "grid size-8 place-items-center rounded-lg hover:bg-zinc-800",
          open && (children ? "ring-indigo-500/50!" : "bg-zinc-800 text-zinc-100"),
        )}
      >
        {children ?? (
          <svg viewBox="0 0 16 16" className="size-4 fill-current" aria-hidden="true">
            <circle cx="3" cy="8" r="1.4" />
            <circle cx="8" cy="8" r="1.4" />
            <circle cx="13" cy="8" r="1.4" />
          </svg>
        )}
      </button>
      {open &&
        createPortal(
          <div
            ref={panel}
            role="menu"
            style={style}
            className="animate-pop-in z-[95] min-w-52 rounded-xl border border-zinc-800 bg-zinc-900/95 p-1.5 text-sm shadow-2xl shadow-black/30 backdrop-blur"
          >
            {header && <div className="mb-1 border-b border-zinc-800 px-2.5 pt-1.5 pb-2.5">{header}</div>}
            {items.map((item, i) =>
              item === "divider" ? (
                <div key={i} className="mx-1 my-1 h-px bg-zinc-800" />
              ) : (
                <button
                  key={i}
                  type="button"
                  role="menuitem"
                  disabled={item.disabled}
                  onClick={() => {
                    close();
                    item.onSelect();
                  }}
                  className={cx(
                    "flex w-full cursor-pointer items-center gap-2.5 rounded-lg px-2.5 py-2 text-left whitespace-nowrap transition hover:bg-zinc-800 disabled:cursor-not-allowed disabled:opacity-40",
                    item.danger ? "text-rose-400" : "text-zinc-300 hover:text-zinc-50",
                  )}
                >
                  {item.icon && <Icon name={item.icon} className="size-4 opacity-70" />}
                  {item.label}
                </button>
              ),
            )}
          </div>,
          document.body,
        )}
    </>
  );
}
