import type { ReactNode } from 'react';
import { Folder, Link2 } from 'lucide-react';
import { useT } from '../i18n';
import { Bit, Card, FolderMark, Gap, Rail, Row, Scene, Stack, Token } from './explain/Explain';
import { useSteps } from './explain/useSteps';

// 1: across (symlink: the tool's own files go to the source first)  2: here (symlink: the link)
// 3: symlink: here  4: react is edited in the source  5: the change goes along the link
// 6: what the tool sees
const WAITS: Record<string, readonly number[]> = {
  merge: [740, 0, 750, 480, 580, 0],
  copy: [740, 0, 750, 480, 0, 0],
  symlink: [740, 620, 750, 480, 580, 0],
};
const [TOP, REACT, VUE, OWN] = [17, 48, 75, 102];

/** What the saved default mode does to a tool's skills folder, then what an edit in the source does. */
export default function ModeScene({ mode }: { mode: string }) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS[mode] ?? WAITS.merge, mode, undefined, true);
  const merge = mode === 'merge';
  const copy = mode === 'copy';
  const whole = mode === 'symlink';
  const here = step >= (whole ? 3 : 2);
  const edited = <span className="ss-tag warn">{t('settings.mode.demo.edited')}</span>;
  const kind = (
    <Stack>
      <Bit on={merge} from="still">
        <Link2 size={15} />
      </Bit>
      <Bit on={!merge} from="still">
        <FolderMark open={false} />
      </Bit>
    </Stack>
  );
  const how = (on: boolean): ReactNode => (
    <>
      <Bit on={merge && on} from="still">
        {t('settings.mode.demo.link')}
      </Bit>
      <Bit on={copy && on} from="still">
        {t('settings.mode.demo.copy')}
      </Bit>
    </>
  );
  return (
    <Scene
      from={t('settings.mode.demo.from')}
      to={t('settings.mode.demo.to')}
      caption={t(`settings.mode.demo.${whole ? 'symlink' : copy ? 'copying' : 'merge'}`)}
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-cols">
        <Card icon={<FolderMark open={step >= 1} />} name="~/.config/…/skills">
          <Row
            icon={<FolderMark open={false} />}
            name="react"
            end={
              <Bit on={step >= 4} from="below">
                {edited}
              </Bit>
            }
          />
          <Row icon={<FolderMark open={false} />} name="vue" />
          <Bit on={whole && step >= 2} from="right">
            <Row
              icon={<FolderMark open={false} />}
              name="my-note"
              end={t('settings.mode.demo.moved')}
            />
          </Bit>
        </Card>
        <Gap>
          <Rail on={merge && step >= 1} y={REACT} />
          <Rail on={merge && step >= 1} y={VUE} delay={0.12} />
          <Rail on={whole && step >= 2} y={TOP} />
          {[REACT, VUE].map((y, i) => (
            <Token key={y} go={copy && step === 1} there={copy && step > 1} y={y} delay={i * 0.12}>
              <Folder size={14} />
            </Token>
          ))}
          <Token go={whole && step === 1} there={whole && step > 1} y={OWN} back>
            <Folder size={14} />
          </Token>
          <Token go={!copy && step === 5} there={!copy && step > 5} y={whole ? TOP : REACT} />
        </Gap>
        <Card
          icon={<FolderMark open={here} />}
          name="~/.claude/skills"
          end={
            <Bit on={whole && here} from="below" delay={0.12}>
              <span className="ss-tag inf">
                <Link2 size={11} />
                {t('settings.mode.demo.link')}
              </span>
            </Bit>
          }
        >
          <Bit on={here}>
            <Row
              icon={kind}
              name="react"
              end={
                <>
                  {how(step < 6)}
                  <Bit on={!copy && step >= 6} from="below">
                    <span className="ss-tag ok">{t('settings.mode.demo.edited')}</span>
                  </Bit>
                  <Bit on={copy && step >= 6} from="below">
                    <span className="ss-tag">{t('settings.mode.demo.stale')}</span>
                  </Bit>
                </>
              }
            />
          </Bit>
          <Bit on={here} delay={0.12}>
            <Row icon={kind} name="vue" end={how(true)} />
          </Bit>
          <Bit on={!whole || step < 1 || here} delay={whole && here ? 0.2 : 0}>
            <Row
              icon={<FolderMark open={false} />}
              name="my-note"
              end={
                <Bit on={!whole || step < 1} from="still">
                  {t('settings.mode.demo.own')}
                </Bit>
              }
            />
          </Bit>
        </Card>
      </div>
    </Scene>
  );
}
