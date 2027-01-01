import { Component, type ReactNode } from 'react';
import { AlertTriangle } from 'lucide-react';
import { useT } from '../i18n';
import { canReload, isLoadFailure, reloadOnce } from '../lib/loadFailure';
import Card from './Card';
import Button from './Button';

interface Props {
  children: ReactNode;
}
interface State {
  hasError: boolean;
  error: Error | null;
  reloading: boolean;
}

export class ErrorBoundary extends Component<Props, State> {
  state: State = { hasError: false, error: null, reloading: false };

  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error, reloading: isLoadFailure(error) && canReload() };
  }

  // Only here, where the page is gone already. Elsewhere a reload could take unsaved edits with it.
  componentDidCatch() {
    if (!this.state.reloading) return;
    void reloadOnce().then((reloaded) => {
      if (!reloaded) this.setState({ reloading: false });
    });
  }

  render() {
    // The message would only flash before the new page.
    if (this.state.reloading) return null;
    if (this.state.hasError) return <PageError error={this.state.error} />;
    return this.props.children;
  }
}

function PageError({ error }: { error: Error | null }) {
  const t = useT();
  const load = isLoadFailure(error);
  return (
    <div className="p-8 max-w-lg mx-auto mt-16">
      <Card>
        <div role="alert" className="flex items-start gap-3">
          <AlertTriangle size={24} className="text-bad shrink-0 mt-0.5" />
          <div className="min-w-0">
            <h2 className="text-xl font-bold text-ink mb-2">
              {t(load ? 'pageError.load.title' : 'pageError.title')}
            </h2>
            <p className="text-ink-2 mb-4 [overflow-wrap:anywhere]">
              {load ? t('pageError.load.text') : error?.message || t('pageError.text')}
            </p>
            <Button variant="secondary" onClick={() => window.location.reload()}>
              {t('pageError.reload')}
            </Button>
          </div>
        </div>
      </Card>
    </div>
  );
}
