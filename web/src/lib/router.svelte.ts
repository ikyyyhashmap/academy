export interface RouteMatch {
  pathname: string;
  section:
    | 'dashboard'
    | 'roadmaps'
    | 'courses'
    | 'practice'
    | 'workspace'
    | 'exams'
    | 'classrooms'
    | 'playground'
    | 'blog'
    | 'leaderboard'
    | 'settings'
    | 'admin'
    | 'login';
  param: string | null;
}

function parseLocation(pathname: string): RouteMatch {
  const clean = pathname === '/' ? '/' : pathname.replace(/\/+$/, '') || '/';
  if (clean === '/') {
    return { pathname: '/', section: 'dashboard', param: null };
  }
  const parts = clean.split('/').filter(Boolean);
  const head = parts[0] ?? 'dashboard';
  const param = parts[1] ?? null;

  switch (head) {
    case 'roadmaps':
      return { pathname: clean, section: 'roadmaps', param };
    case 'courses':
      return { pathname: clean, section: 'courses', param };
    case 'practice':
      return { pathname: clean, section: 'practice', param };
    case 'workspace':
      return { pathname: clean, section: 'workspace', param };
    case 'exams':
      return { pathname: clean, section: 'exams', param };
    case 'classrooms':
      return { pathname: clean, section: 'classrooms', param };
    case 'playground':
      return { pathname: clean, section: 'playground', param };
    case 'blog':
      return { pathname: clean, section: 'blog', param };
    case 'leaderboard':
      return { pathname: clean, section: 'leaderboard', param };
    case 'settings':
      return { pathname: clean, section: 'settings', param };
    case 'admin':
      return { pathname: clean, section: 'admin', param };
    case 'login':
      return { pathname: clean, section: 'login', param };
    default:
      return { pathname: '/', section: 'dashboard', param: null };
  }
}

class Router {
  current = $state<RouteMatch>(
    typeof window !== 'undefined'
      ? parseLocation(window.location.pathname)
      : { pathname: '/', section: 'dashboard', param: null }
  );

  constructor() {
    if (typeof window === 'undefined') return;
    window.addEventListener('popstate', () => {
      this.current = parseLocation(window.location.pathname);
    });
  }

  navigate(to: string): void {
    if (typeof window === 'undefined') return;
    const normalized = to.startsWith('/') ? to : `/${to}`;
    if (window.location.pathname !== normalized) {
      window.history.pushState(null, '', normalized);
    }
    this.current = parseLocation(normalized);
  }
}

export const router = new Router();

export function handleNavClick(event: MouseEvent, to: string): void {
  if (
    event.defaultPrevented ||
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  ) {
    return;
  }
  event.preventDefault();
  router.navigate(to);
}
