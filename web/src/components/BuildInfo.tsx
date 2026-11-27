import { cx } from "./ui";

export const appVersion = `v${__APP_VERSION__}`;

const commit = (import.meta.env.VITE_COMMIT ?? "").slice(0, 7);

const builtAt = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(new Date(__APP_BUILT_AT__));

export const buildLabel = [appVersion, commit && `build ${commit}`, builtAt].filter(Boolean).join(" · ");

export function BuildInfo({ className }: { className?: string }) {
  return (
    <span className={cx("tabular-nums", className)} title={`Built ${__APP_BUILT_AT__}`}>
      {buildLabel}
    </span>
  );
}
