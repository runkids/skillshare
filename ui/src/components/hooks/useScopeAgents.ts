import { useAppContext } from '../../context/AppContext';
import { scopeAgents } from './hooksView';

/** The Agents a hook can go to here: in `project`, or in the config this dashboard manages. */
export const useScopeAgents = (project?: string) => {
  const { isProjectMode } = useAppContext();
  return scopeAgents(isProjectMode || Boolean(project));
};
