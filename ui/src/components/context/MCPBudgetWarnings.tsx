import { Link } from 'react-router-dom';
import { Plug } from 'lucide-react';
import type { useMcpOverBudget } from '../../hooks/useSharedQueries';
import { useT } from '../../i18n';
import { groupKey, groupLabel, kTokens } from './contextCost';

/** One warning per MCP target whose counted tool definitions exceed warn_mcp_tool_tokens. */
export default function MCPBudgetWarnings({ budget, over }: ReturnType<typeof useMcpOverBudget>) {
  const t = useT();
  return over.map((g) => (
    <div key={groupKey(g)} className="ss-note warn !items-center">
      <Plug size={16} />
      <span className="flex-1">
        <b>{t('context.mcp.over')}</b>{' '}
        {t('context.mcp.overDetail', {
          actual: kTokens(g.tokens),
          budget: kTokens(budget),
          agent: groupLabel(g),
        })}{' '}
        {t('sync.budget.mcpBiggest', {
          names: g.servers
            .filter((s) => s.checked)
            .slice(0, 3)
            .map((s) => `${s.name} ${kTokens(s.tokens)}`)
            .join(', '),
        })}
      </span>
      <Link to={`/context?tab=mcp&agent=${encodeURIComponent(groupKey(g))}`} className="ss-btn sm">
        {t('sync.budget.analyze')}
      </Link>
    </div>
  ));
}
