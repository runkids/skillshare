import { TriangleAlert } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { PathOverlap } from '../../api/client';
import { useI18n, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { joinList } from '../targets/targetView';

const SHOWN_SKILLS = 5;

/**
 * One row per overlap: what happens on the first line, what to do about it
 * below. withDoctor links the rows without a fix here to the Health Check.
 */
export function PathOverlapItems({
  items,
  withDoctor,
}: {
  items: PathOverlap[];
  withDoctor?: boolean;
}) {
  const t = useT();
  const { locale } = useI18n();

  const fact = (o: PathOverlap) => {
    const path = shortenHome(o.path);
    const targets = joinList(o.targets, locale);
    if (!o.scanner)
      return o.keep
        ? t('sync.overlap.sharedKeep', { targets, path, keep: o.keep })
        : t('sync.overlap.shared', { targets, path });
    const params = { scanner: o.scanner, writers: targets, path };
    const skills = o.skills ?? [];
    if (o.unknown || skills.length === 0) return t('sync.overlap.readsUnknown', params);
    const names =
      skills.length > SHOWN_SKILLS
        ? t('sync.overlap.moreSkills', {
            names: skills.slice(0, SHOWN_SKILLS).join(t('mcp.tools.partSeparator')),
            count: skills.length,
          })
        : joinList(skills, locale);
    return t('sync.overlap.reads', { ...params, skills: names });
  };

  // A target reading several folders gets its fix once, under the last of them.
  const lastOf = new Map(items.map((o, i) => [o.scanner, i]));
  const writersOf = (scanner: string) => [
    ...new Set(items.filter((x) => x.scanner === scanner).flatMap((x) => x.targets)),
  ];

  return (
    <div className="flex min-w-0 flex-1 flex-col gap-2.5">
      {items.map((o, i) => {
        const last = !o.scanner || lastOf.get(o.scanner) === i;
        const fixes: string[] = [];
        if (o.scanner && last && o.turn_off_skills)
          fixes.push(
            t('sync.overlap.turnOff', {
              scanner: o.scanner,
              writers: joinList(writersOf(o.scanner), locale),
            }),
          );
        if (o.scanner && last && o.skip_var)
          fixes.push(t('sync.overlap.skipVar', { scanner: o.scanner, name: o.skip_var }));
        return (
          <div key={(o.scanner ?? '') + o.path} className="flex items-center gap-3">
            <div className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="break-words">{fact(o)}</span>
              {fixes.map((f) => (
                <span key={f} className="break-words text-ink-3">
                  {f}
                </span>
              ))}
            </div>
            {last &&
              (o.scanner && o.turn_off_skills ? (
                <Link
                  to={`/targets/${encodeURIComponent(o.scanner)}`}
                  className="ss-btn sm shrink-0"
                >
                  {t('sync.overlap.goTo', { name: o.scanner })}
                </Link>
              ) : (
                withDoctor && (
                  <Link to="/doctor" className="ss-btn sm shrink-0">
                    {t('sync.openDoctor')}
                  </Link>
                )
              ))}
          </div>
        );
      })}
    </div>
  );
}

/** Says which target reads which folder and what it loads from there, or which targets sync to one folder. */
export default function PathOverlapNotice({ items }: { items?: PathOverlap[] | null }) {
  if (!items?.length) return null;
  return (
    <div className="ss-note warn !items-start">
      <TriangleAlert size={16} className="mt-[3px] shrink-0" />
      <PathOverlapItems items={items} withDoctor />
    </div>
  );
}
