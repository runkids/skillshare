import { useMemo, useState } from 'react';
import { ArrowLeft, MonitorDown, Pause, Play, RotateCcw, Star, X } from 'lucide-react';
import { useT } from '../../i18n';
import DialogShell from '../DialogShell';
import { inApp } from '../../lib/embeddingApp';
import { CHAPTERS, type Film } from './clips';
import { Stage } from './Stage';
import StoryClip from './StoryClip';
import { paced } from './story';
import { usePlayer } from './usePlayer';

const REPO = 'https://github.com/runkids/skillshare';
/** The page that says which file is for which computer */
const APP = 'https://skillshare.runkids.cc/docs/getting-started/desktop-app/';

type T = ReturnType<typeof useT>;
const linesOf = (t: T, id: string, film: Film) =>
  film.says.map((_, i) => t(`guide.say.${id}.${i + 1}`));
const length = (cues: readonly number[]) => {
  const seconds = Math.round(cues[cues.length - 1] / 1000);
  return `0:${String(seconds).padStart(2, '0')}`;
};

function Player({ id, film, onBack }: { id: string; film: Film; onBack: () => void }) {
  const t = useT();
  const lines = useMemo(() => linesOf(t, id, film), [t, id, film]);
  const cues = useMemo(() => paced(film.cues, film.says, lines), [film, lines]);
  const { step, playing, over, bar, end, seek, toggle } = usePlayer(cues);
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
          ref={bar}
          type="range"
          min={0}
          max={end}
          step={100}
          defaultValue={0}
          aria-label={t('guide.position')}
          onInput={(e) => seek(Number(e.currentTarget.value))}
        />
        <span>{length(cues)}</span>
      </div>
    </div>
  );
}

/** Every guide in one list; picking one plays it, in front of the darkened page. */
export default function Guide({ onClose }: { onClose: () => void }) {
  const t = useT();
  const [playing, setPlaying] = useState<{ id: string; film: Film } | null>(null);
  const [last, setLast] = useState('');
  const back = () => setPlaying(null);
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
          <div className="ss-chapters">
            {CHAPTERS.map(({ name, icon: Icon, clips }) => (
              <section key={name}>
                <h3>
                  <Icon size={16} />
                  {t(name)}
                </h3>
                {clips.map(({ id, film }) => (
                  <button
                    key={id}
                    type="button"
                    autoFocus={id === last}
                    onClick={() => {
                      setLast(id);
                      setPlaying({ id, film });
                    }}
                  >
                    <Play size={13} />
                    <span>{t(`guide.clip.${id}`)}</span>
                    <small>{length(paced(film.cues, film.says, linesOf(t, id, film)))}</small>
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
