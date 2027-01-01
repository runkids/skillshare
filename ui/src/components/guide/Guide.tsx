import { useMemo, useState } from 'react';
import { ArrowLeft, MonitorDown, Pause, Play, RotateCcw, Star, X } from 'lucide-react';
import { useT } from '../../i18n';
import DialogShell from '../DialogShell';
import { inApp } from '../../lib/embeddingApp';
import { CHAPTERS, HIGHLIGHTS, type Clip, type Film } from './clips';
import { Stage } from './Stage';
import StoryClip from './StoryClip';
import { paced } from './story';
import { clock, usePlayer } from './usePlayer';

const REPO = 'https://github.com/runkids/skillshare';
/** The page that says which file is for which computer */
const APP = 'https://skillshare.runkids.cc/docs/getting-started/desktop-app/';

type T = ReturnType<typeof useT>;
const linesOf = (t: T, id: string, film: Film) =>
  film.says.map((_, i) => t(`guide.say.${id}.${i + 1}`));
const length = (cues: readonly number[]) => clock(cues[cues.length - 1]);

function Player({ id, film, onBack }: { id: string; film: Film; onBack: () => void }) {
  const t = useT();
  const lines = useMemo(() => linesOf(t, id, film), [t, id, film]);
  const cues = useMemo(() => paced(film.cues, film.says, lines), [film, lines]);
  const { step, playing, over, bar, end, toggle } = usePlayer(cues);
  const line = film.says.filter((from) => from <= step).length;
  const act = t(over ? 'explain.replay' : playing ? 'guide.pause' : 'guide.play');
  return (
    <div className="ss-player">
      <div className="ss-player-h">
        <button
          type="button"
          className="ss-film-icon"
          onClick={onBack}
          aria-label={t('guide.all')}
          title={t('guide.all')}
        >
          <ArrowLeft size={22} />
        </button>
        <h2>{t(`guide.clip.${id}`)}</h2>
      </div>
      <Stage>
        {(tall) =>
          film.story ? (
            <StoryClip story={film.story} step={step} tall={tall} />
          ) : (
            film.Clip && <film.Clip step={step} tall={tall} />
          )
        }
      </Stage>
      <p className="sr-only">{lines.join(' ')}</p>
      <p key={line} className="ss-film-say" aria-hidden="true">
        {lines[line - 1]}
      </p>
      <div className="ss-player-f">
        <button
          type="button"
          className="ss-film-icon"
          autoFocus
          onClick={toggle}
          aria-label={act}
          title={act}
        >
          {over ? <RotateCcw size={18} /> : playing ? <Pause size={18} /> : <Play size={18} />}
        </button>
        <input
          type="range"
          min={0}
          max={end}
          step="any"
          defaultValue={0}
          aria-label={t('guide.position')}
          {...bar}
        />
        <span>{length(cues)}</span>
      </div>
    </div>
  );
}

/** What skillshare is good for, then every how-to; picking one plays it, in front of the darkened page. */
export default function Guide({ onClose }: { onClose: () => void }) {
  const t = useT();
  const [playing, setPlaying] = useState<{ id: string; film: Film } | null>(null);
  const [last, setLast] = useState('');
  const back = () => setPlaying(null);
  const open = ({ id, film }: Clip) => ({
    autoFocus: id === last,
    onClick: () => {
      setLast(id);
      setPlaying({ id, film });
    },
  });
  const time = ({ id, film }: Clip) => (
    <small>{length(paced(film.cues, film.says, linesOf(t, id, film)))}</small>
  );
  return (
    <DialogShell
      open
      onClose={playing ? back : onClose}
      maxWidth="full"
      padding="none"
      className="ss-film"
      ariaLabel={t('guide.title')}
    >
      <button
        type="button"
        className="ss-film-icon ss-film-x"
        onClick={onClose}
        aria-label={t('common.close')}
        title={t('common.close')}
      >
        <X size={20} />
      </button>
      {playing ? (
        <Player key={playing.id} {...playing} onBack={back} />
      ) : (
        <div className="ss-film-list">
          <div className="ss-film-top">
            <h2>{t('guide.title')}</h2>
            <div className="ss-film-links">
              {!inApp() && (
                <a href={APP} target="_blank" rel="noreferrer" className="ss-film-btn">
                  <MonitorDown size={16} />
                  {t('guide.app')}
                </a>
              )}
              <a href={REPO} target="_blank" rel="noreferrer" className="ss-film-btn">
                <Star size={16} />
                {t('dashboard.starCta.link')}
              </a>
            </div>
          </div>
          <h3 className="ss-film-part">{t('guide.highlights')}</h3>
          <div className="ss-highlights">
            {HIGHLIGHTS.map(({ icon: Icon, ...clip }) => (
              <button key={clip.id} type="button" {...open(clip)}>
                <Icon size={20} />
                <b>{t(`guide.clip.${clip.id}`)}</b>
                <span>{t(`guide.why.${clip.id}`)}</span>
                {time(clip)}
              </button>
            ))}
          </div>
          <h3 className="ss-film-part">{t('guide.howto')}</h3>
          <div className="ss-chapters">
            {CHAPTERS.map(({ name, icon: Icon, clips }) => (
              <section key={name}>
                <h4>
                  <Icon size={16} />
                  {t(name)}
                </h4>
                {clips.map((clip) => (
                  <button key={clip.id} type="button" {...open(clip)}>
                    <Play size={13} />
                    <span>{t(`guide.clip.${clip.id}`)}</span>
                    {time(clip)}
                  </button>
                ))}
              </section>
            ))}
          </div>
        </div>
      )}
    </DialogShell>
  );
}
