import { describe, expect, it } from 'vitest';
import { translate } from '../../i18n';
import { keyedMessage, outcomeMessage, outcomeStatus } from './outcomeText';

const t = (key: string, params?: Parameters<typeof translate>[2], fallback?: string) =>
  translate('zh-TW', key, params, fallback);

describe('plugin outcome translations', () => {
  it.each([
    ['installed', '已安裝'],
    ['unchanged', '沒有變更'],
    ['saved', '已儲存'],
    ['removed', '已移除'],
    ['excluded', '已排除'],
    ['imported', '已匯入'],
    ['configured', '已設定'],
    ['failed', '失敗'],
  ])('localizes the %s status', (status, expected) => {
    expect(outcomeStatus(t, status)).toBe(expected);
  });

  it.each([
    [
      'Native installation recorded. Reload the Agent and complete any required login or hook trust.',
      '已記錄原生安裝。請重新載入 Agent，並完成必要的登入或 hooks 信任確認。',
    ],
    ['Removed from Skillshare.', '已從 Skillshare 移除。'],
    [
      'Native plugin removed; shared marketplaces are retained.',
      '已移除原生 plugin；共用 marketplace 會保留。',
    ],
    [
      'Removed from this target; plugin definition retained.',
      '已從這個工具移除；plugin 定義會保留。',
    ],
    [
      'Existing installation adopted without changing its enabled state.',
      '已納入既有安裝，未變更其啟用狀態。',
    ],
    [
      'Native operation completed, but recording its result failed; inspect status before retrying.',
      '原生操作已完成，但無法記錄結果；重試前請先檢查狀態。',
    ],
  ])('localizes the fixed message: %s', (message, expected) => {
    expect(outcomeMessage(t, message)).toBe(expected);
  });

  it('shows option changes as part of native adoption without duplicating an options message', () => {
    const options = { set: ['mode'], unset: ['old'] };
    const note = '在 Claude Code 的使用者設定中設定 plugin 選項：mode；移除：old。';
    const messageKey = 'plugins.note.nativeAdopted';
    expect(keyedMessage(t, { messageKey, options })).toBe(`${t(messageKey)} ${note}`);
    expect(
      keyedMessage(t, {
        messageKey: 'plugins.note.optionsSetUnset',
        messageArgs: { set: 'mode', unset: 'old' },
        options,
      }),
    ).toBe(note);
  });

  it('preserves unknown statuses and native error details', () => {
    expect(outcomeStatus(t, 'new-status')).toBe('new-status');
    expect(outcomeMessage(t, 'Native authentication required')).toBe(
      'Native authentication required',
    );
    expect(outcomeMessage(t, '')).toBe('');
  });
});
