import { useId, useState, type KeyboardEvent, type ReactNode } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, AlertTriangle, Lock, X } from 'lucide-react';
import { pluginsApi, type PluginOption, type PluginRequest } from '../../api/plugins';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import CopyButton from '../CopyButton';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import EmptyState from '../EmptyState';
import { Input } from '../Input';
import { Select } from '../Select';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import Switch from '../Switch';
import { useToast } from '../Toast';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import { keyedMessage } from './outcomeText';
import { pluginErrorMessage } from './pluginError';
import { failureText } from './pluginsFlow';
import {
  addTag,
  effective,
  loadedDrafts,
  managed,
  payload,
  problem,
  same,
  shared,
  source,
  text,
  type Draft,
  type Drafts,
} from './pluginOptions';

interface Props {
  name: string;
  target: string;
  /** The Agent's name for people. */
  label: string;
  /** The Claude Code version the Agent reported, when it answered. */
  version?: string;
  onClose: () => void;
}

/** The options a Claude Code plugin declares: which of them config.yaml manages, and the values it gives them. */
export default function PluginOptionsDialog({ name, target, label, version, onClose }: Props) {
  const t = useT();
  const cache = useQueryClient();
  const { toast } = useToast();
  const loaded = useQuery({
    queryKey: queryKeys.pluginOptions(name, target),
    queryFn: ({ signal }) => pluginsApi.options(name, target, signal),
    // A dialog that opens again shows what the settings hold now.
    gcTime: 0,
    retry: false,
  });
  const options = loaded.data?.options ?? [];
  const id = loaded.data?.id ?? '';
  const [edits, setEdits] = useState<Drafts | null>(null);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState('');
  const start = loaded.data ? loadedDrafts(options) : {};
  const drafts = edits ?? start;
  const sharedOptions = shared(options);
  const secret = options.filter((o) => o.sensitive);
  const changed = sharedOptions.filter((o) => !same(drafts[o.key], start[o.key]));
  const invalid = sharedOptions.some((o) => problem(o, drafts[o.key]));
  const set = (key: string, value: Draft) => setEdits({ ...drafts, [key]: value });

  const save = async () => {
    const request: PluginRequest = {
      action: 'options',
      name,
      targets: [target],
      options: payload(options, drafts),
    };
    setSaving(true);
    setFailure('');
    try {
      const plan = await pluginsApi.preview(request);
      if (plan.blocked) {
        setFailure(
          plan.changes
            .filter((c) => c.action === 'blocked')
            .map((c) => keyedMessage(t, c))
            .join(' ') || t('plugins.blocked'),
        );
        return;
      }
      // Nothing differs from config.yaml: there is nothing to apply.
      if (plan.changes.every((c) => c.action === 'noop')) {
        onClose();
        return;
      }
      const response = await pluginsApi.apply(request, plan.revision);
      const failed = failureText(t, response);
      if (failed) {
        setFailure(failed);
        return;
      }
      void invalidate(cache, 'pluginOptionsSaved');
      toast(t('plugins.options.saved'), 'success');
      onClose();
    } catch (e) {
      setFailure(pluginErrorMessage(e, t));
    } finally {
      setSaving(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={saving}
      ariaLabel={t('plugins.options.title')}
      maxWidth="xl"
      padding="none"
    >
      <DialogHeader
        title={t('plugins.options.title')}
        subtitle={t('plugins.options.intro')}
        onClose={onClose}
        closeDisabled={saving}
      />
      <div className="db overflow-y-auto">
        <div className="flex items-center gap-2 text-xs text-ink-2">
          <AgentIcon target={target} size={16} />
          <span>
            <span className="font-mono">{name}</span> · {label}
          </span>
          {version && (
            <span className="ml-auto flex items-center gap-1.5 text-ink-3">
              <span className="size-1.5 rounded-full bg-ok" aria-hidden="true" />
              {t('plugins.options.supported', { version })}
            </span>
          )}
        </div>
        {loaded.isPending && (
          <div className="flex items-center gap-2 py-6 text-[13px] text-ink-3">
            <Spinner size="sm" />
            {t('plugins.options.loading')}
          </div>
        )}
        {loaded.error && (
          <div role="alert" className="ss-note bad">
            <AlertCircle size={16} aria-hidden="true" />
            <span className="flex-1">{pluginErrorMessage(loaded.error, t)}</span>
          </div>
        )}
        {loaded.data && options.length === 0 && (
          <EmptyState compact description={t('plugins.options.none')} />
        )}
        {sharedOptions.length > 0 && (
          <div>
            <h3 className="mb-0.5 mt-2 text-[13px] font-semibold text-ink-2">
              {t('plugins.options.shared')}
            </h3>
            {sharedOptions.map((o) => (
              <OptionRow
                key={o.key}
                option={o}
                draft={drafts[o.key]}
                changed={!same(drafts[o.key], start[o.key])}
                onChange={(v) => set(o.key, v)}
                onRevert={() => set(o.key, start[o.key])}
              />
            ))}
          </div>
        )}
        {secret.length > 0 && (
          <div>
            <h3 className="mb-2 mt-2 text-[13px] font-semibold text-ink-2">
              {t('plugins.options.local')}
            </h3>
            <div className="flex flex-col gap-3 rounded-[var(--r-inner)] bg-sunken p-3.5">
              {secret.map((o) => (
                <div key={o.key} className="flex flex-wrap items-center gap-2">
                  <span className="font-semibold">{o.title || o.key}</span>
                  <span className="ss-tag">
                    <Lock size={11} aria-hidden="true" />
                    sensitive
                  </span>
                  <span className={`ml-auto text-xs ${o.configured ? 'text-ok' : 'text-ink-3'}`}>
                    {t(
                      o.configured ? 'plugins.options.configured' : 'plugins.options.notConfigured',
                    )}
                  </span>
                </div>
              ))}
              <p className="text-[13px] text-ink-2">{t('plugins.options.sensitiveHelp')}</p>
              <div className="flex items-center gap-2 rounded-[var(--r-in)] border border-line bg-surface py-1 pl-3 pr-1.5">
                <code className="min-w-0 flex-1 truncate font-mono text-[13px]">
                  /plugin configure {id}
                </code>
                <CopyButton
                  value={`/plugin configure ${id}`}
                  title={t('common.copy')}
                  label={t('common.copy')}
                  copiedLabel={t('memory.copied')}
                  className="min-h-6 px-2 text-xs"
                />
              </div>
            </div>
          </div>
        )}
        {failure && (
          <div role="alert" className="ss-note bad">
            <AlertCircle size={16} aria-hidden="true" />
            <span className="flex-1">{failure}</span>
          </div>
        )}
      </div>
      <div className="df flex-wrap">
        <span
          className={`mr-auto text-[13px] font-medium ${changed.length ? 'text-link' : 'text-ink-3'}`}
        >
          {changed.length
            ? t(plural('plugins.options.changes', changed.length), { count: changed.length })
            : t('plugins.options.noChanges')}
        </span>
        <Button variant="ghost" onClick={onClose} disabled={saving}>
          {t('common.cancel')}
        </Button>
        <Button
          loading={saving}
          disabled={changed.length === 0 || invalid || !loaded.data}
          onClick={() => void save()}
        >
          {t('common.save')}
        </Button>
        <p className="w-full text-xs text-ink-3">{t('plugins.options.saveNote')}</p>
      </div>
    </DialogShell>
  );
}

function OptionRow({
  option: o,
  draft,
  changed,
  onChange,
  onRevert,
}: {
  option: PluginOption;
  draft: Draft;
  changed: boolean;
  onChange: (v: Draft) => void;
  onRevert: () => void;
}) {
  const t = useT();
  const labelId = useId();
  const on = draft !== undefined;
  const value = draft ?? effective(o);
  const origin = source(o);
  const wrong = problem(o, draft);
  const now = managed(draft);
  const differs =
    now !== undefined &&
    o.current !== null &&
    o.current !== undefined &&
    text(now) !== text(o.current);
  const text_ = (v: Draft) => (v === undefined ? '' : text(v));
  let control: ReactNode;
  if (o.type === 'boolean') {
    control = (
      <Switch checked={value === true} aria-labelledby={labelId} onChange={(v) => onChange(v)} />
    );
  } else if (o.multiple) {
    control = (
      <TagInput
        label={o.title || o.key}
        tags={value as string[]}
        onChange={(tags) => onChange(tags)}
      />
    );
  } else if (o.choices) {
    const choices = o.choices.map((c) => ({ value: c, label: c }));
    control =
      o.choices.length <= 3 && o.choices.every((c) => c.length <= 12) ? (
        <SegmentedControl
          value={value as string}
          onChange={onChange}
          options={choices}
          labelledBy={labelId}
        />
      ) : (
        <Select
          ariaLabel={o.title || o.key}
          value={value as string}
          onChange={onChange}
          options={choices}
          size="sm"
          align="end"
        />
      );
  } else if (o.type === 'number') {
    control = (
      <div className="w-32">
        <Input
          type="number"
          size="sm"
          aria-labelledby={labelId}
          aria-invalid={!!wrong}
          className={`font-mono ${wrong ? 'err' : ''}`}
          min={o.min}
          max={o.max}
          value={value as string}
          onChange={(e) => onChange(e.target.value)}
        />
      </div>
    );
  } else {
    control = (
      <div className="w-64 max-w-full">
        <Input
          size="sm"
          aria-labelledby={labelId}
          className="font-mono"
          value={value as string}
          onChange={(e) => onChange(e.target.value)}
        />
      </div>
    );
  }
  return (
    <div className="flex flex-wrap items-center gap-x-5 gap-y-3 border-b border-line-soft py-3.5 last:border-b-0">
      <div className="flex min-w-[220px] flex-1 flex-col gap-1">
        <span className="flex flex-wrap items-center gap-2">
          <span id={labelId} className="text-[13px] font-semibold">
            {o.title || o.key}
          </span>
          {o.title && <span className="font-mono text-[11px] text-ink-3">{o.key}</span>}
          {changed && (
            <>
              <span className="ss-tag inf">{t('plugins.options.changed')}</span>
              <button type="button" className="ss-more min-h-6" onClick={onRevert}>
                {t('plugins.options.revert')}
              </button>
            </>
          )}
        </span>
        {o.description && <span className="text-xs text-ink-2">{o.description}</span>}
        {!on && origin && (
          <span className="text-xs text-ink-3">
            {t(origin === 'claude' ? 'plugins.options.usesClaude' : 'plugins.options.usesDefault')}
          </span>
        )}
        {wrong && (
          <span className="text-xs text-bad">
            {wrong === 'number'
              ? t('plugins.options.notNumber')
              : t('plugins.options.outOfRange', {
                  min: String(o.min ?? '…'),
                  max: String(o.max ?? '…'),
                })}
          </span>
        )}
        {differs && (
          <span className="flex items-center gap-1.5 text-xs text-warn">
            <AlertTriangle size={12} aria-hidden="true" />
            {t('plugins.options.differs', { current: text_(o.current as Draft) })}
          </span>
        )}
        {on && (
          <button
            type="button"
            className="ss-more min-h-6 self-start !text-xs !font-normal"
            onClick={() => onChange(undefined)}
          >
            {t('plugins.options.unmanage')}
          </button>
        )}
      </div>
      <div className={on ? '' : 'opacity-60'}>{control}</div>
    </div>
  );
}

/** A string list: chips with a remove button each, and a box where Enter adds one. */
function TagInput({
  label,
  tags,
  onChange,
}: {
  label: string;
  tags: string[];
  onChange: (tags: string[]) => void;
}) {
  const t = useT();
  const [draft, setDraft] = useState('');
  const add = () => {
    onChange(addTag(tags, draft));
    setDraft('');
  };
  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    add();
  };
  return (
    <div className="ss-inp !h-auto min-h-[34px] w-64 max-w-full flex-wrap !gap-1.5 !p-1.5">
      {tags.map((tag) => (
        <span key={tag} className="ss-tag !h-6 gap-1 font-mono">
          {tag}
          <button
            type="button"
            className="ss-ib !size-4"
            aria-label={t('plugins.options.removeTag', { tag })}
            onClick={() => onChange(tags.filter((x) => x !== tag))}
          >
            <X size={10} />
          </button>
        </span>
      ))}
      <input
        aria-label={label}
        className="h-6 min-w-24 flex-1 bg-transparent px-1 font-mono text-xs outline-none placeholder:text-ink-3"
        placeholder={t('plugins.options.tagHint')}
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={onKey}
        onBlur={() => draft.trim() && add()}
      />
    </div>
  );
}
