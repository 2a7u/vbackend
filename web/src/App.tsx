import { useEffect, useState } from 'react';
import LandingPage from './pages/LandingPage';
import DownloadPage from './pages/DownloadPage';
import ConsolePage from './pages/ConsolePage';

function resolveRoute(pathname: string): 'landing' | 'download' | 'console' {
  if (pathname.startsWith('/download')) return 'download';
  if (pathname.startsWith('/console') || pathname.startsWith('/admin')) return 'console';
  return 'landing';
}

export default function App() {
  const [route, setRoute] = useState<'landing' | 'download' | 'console'>(() =>
    resolveRoute(window.location.pathname),
  );

  useEffect(() => {
    const onPop = () => setRoute(resolveRoute(window.location.pathname));
    window.addEventListener('popstate', onPop);
    return () => window.removeEventListener('popstate', onPop);
  }, []);

  if (route === 'download') return <DownloadPage />;
  if (route === 'console') return <ConsolePage />;
  return <LandingPage />;
}
