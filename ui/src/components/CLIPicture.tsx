import { Folder } from 'lucide-react';
import { useOverviewQuery } from '../hooks/useSharedQueries';
import { useT } from '../i18n';
import { shortenHome, shortenPath } from '../lib/paths';
import CLIIcon from './CLIIcon';
import { Bit, Card, FolderMark, Gap, OnLine, Rail, Replay, Row, Token } from './explain/Explain';
import { useSteps } from './explain/useSteps';

// 1: the CLI has it  2: it crosses  3: it is in the source
const WAITS = [700, 1250, 0];
const LINE = 36;
/** The longest path the card shows whole */
const FITS = 36;

/**
 * A skill crosses from the CLI into the source folder, as the button is about to make it do. The
 * text beside it says the same, so the picture is hidden from screen readers.
 */
export default function CLIPicture({
  id,
  label,
  skills,
  update = false,
}: {
  id?: string;
  label: string;
  /** Unknown until the command has run */
  skills: string[];
  /** The source has the skill already, and gets its new version */
  update?: boolean;
}) {
  const t = useT();
  const { data: overview } = useOverviewQuery();
  const { box, step, replay } = useSteps(WAITS, `${label} ${skills.join()}`);
  const here = step >= 3;
  const path = shortenHome(overview?.source ?? '');
  const shown = skills.slice(0, 3);
  const fresh = (on: boolean, tone: string) =>
    update && (
      <Bit on={on} from="below">
        <span className={`ss-tag ${tone}`}>{t('install.url.demo.new')}</span>
      </Bit>
    );
  const row = (name: string, on: boolean, tone: string) => (
    <Row key={name} icon={<Folder size={14} />} name={name} end={fresh(on, tone)} />
  );
  return (
    <div ref={box} className="ss-ex ss-ex-cli">
      <Replay onClick={replay} />
      <div className="stage" dir="ltr" aria-hidden="true">
        <Card icon={<CLIIcon id={id} size={16} />} name={label} className="cli">
          {shown.map((name) => row(name, step >= 1, 'warn'))}
        </Card>
        <Gap>
          <Rail on={step >= 2} y={LINE} dashed />
          <Token go={step === 2} there={step > 2} y={LINE}>
            <Folder size={14} />
          </Token>
          <OnLine y={LINE}>
            <Bit on={here} from="below">
              <span className="ss-ex-pill">
                {t(update ? 'update.row.update' : 'resources.install')}
              </span>
            </Bit>
          </OnLine>
        </Gap>
        <Card
          icon={<FolderMark open={here} />}
          name={path.length > FITS ? shortenPath(path) : path}
        >
          {/* An update finds the skill there already; an install brings it. */}
          {shown.map((name) => (
            <Bit key={name} on={update || here}>
              {row(name, here, 'ok')}
            </Bit>
          ))}
        </Card>
      </div>
    </div>
  );
}
