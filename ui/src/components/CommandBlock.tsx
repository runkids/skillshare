/** The exact command a button is about to run. */
export default function CommandBlock({ label, commands }: { label: string; commands: string[] }) {
  return (
    <div className="flex flex-col gap-2">
      <span className="text-[13px] font-semibold">{label}</span>
      <div className="flex flex-col gap-1 rounded-[var(--r-ctl)] border border-line bg-sunken px-3 py-2.5">
        {commands.map((command) => (
          <code key={command} dir="ltr" className="font-mono text-[13px] [overflow-wrap:anywhere]">
            {command}
          </code>
        ))}
      </div>
    </div>
  );
}
