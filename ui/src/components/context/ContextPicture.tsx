import { FileText, MessageSquare, Plug, Wrench } from 'lucide-react';
import { useT } from '../../i18n';
import { Bit, Card, Gap, Rail, Row, Stack, Token } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

// 1: a conversation starts, and every description goes in  2: one skill is used  3: all of it is in
const WAITS = [1100, 620, 0];
const WAITS_MCP = [0];
const SKILLS = ['code-review', 'pdf', 'release'];
const TOOLS = ['create_issue', 'list_prs', 'search_code'];
const ROW = 27;
const TOP = 48;

/** What takes room in a conversation: every description from the start, all of a skill once it is used. */
export default function ContextPicture({ kind }: { kind: 'skills' | 'mcp' }) {
  const t = useT();
  const mcp = kind === 'mcp';
  const { box, step, replay } = useSteps(mcp ? WAITS_MCP : WAITS, kind);
  const names = mcp ? TOOLS : SKILLS;
  const Icon = mcp ? Wrench : FileText;
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-context">
        <Card
          icon={mcp ? <Plug size={14} /> : <FileText size={14} />}
          name={mcp ? 'github' : 'Skills'}
        >
          {names.map((name, i) => (
            <Row
              key={name}
              icon={<Icon size={14} />}
              name={name}
              end={
                !mcp &&
                i === 0 && (
                  <Bit on={step >= 2} from="small">
                    <span className="ss-tag">{t('context.demo.used')}</span>
                  </Bit>
                )
              }
            />
          ))}
        </Card>
        <Gap>
          {names.map((name, i) => (
            <Rail key={name} on={step >= 1} y={TOP + i * ROW} delay={i * 0.1} />
          ))}
          {!mcp && (
            <Token go={step === 2} there={step > 2} y={TOP}>
              <FileText size={14} />
            </Token>
          )}
        </Gap>
        <Card icon={<MessageSquare size={14} />} name={t('context.demo.context')} className="words">
          {names.map((name, i) => {
            const whole = !mcp && i === 0 && step >= 3;
            return (
              <div key={name} className="load">
                <Bit on={step >= 1} from="still" delay={0.4 + i * 0.1} className="room">
                  <span className={`part ${mcp ? 'tool' : ''} ${whole ? 'whole' : ''}`} />
                </Bit>
                <Stack className="what">
                  <Bit on={step >= 1 && !whole} from="still" delay={whole ? 0 : 0.4 + i * 0.1}>
                    {t(mcp ? 'context.demo.tool' : 'context.demo.part')}
                  </Bit>
                  {!mcp && i === 0 && (
                    <Bit on={whole} from="below" delay={0.12}>
                      <b>{t('context.demo.whole')}</b>
                    </Bit>
                  )}
                </Stack>
              </div>
            );
          })}
        </Card>
      </div>
    </PagePicture>
  );
}
