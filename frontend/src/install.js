import { useEffect, useState } from 'react';

const installationAvailable = import.meta.env.PROD && window.isSecureContext;

export function registerStorefrontWorker() {
  if (installationAvailable && 'serviceWorker' in navigator) {
    navigator.serviceWorker
      .register(`${import.meta.env.BASE_URL}service-worker.js`)
      .catch((error) =>
        console.warn('Could not start the Mart offline screen.', error),
      );
  }
}

export function useInstallMart() {
  const [prompt, setPrompt] = useState(null);
  const [installed, setInstalled] = useState(
    () =>
      window.matchMedia('(display-mode: standalone)').matches ||
      navigator.standalone === true,
  );

  useEffect(() => {
    if (!installationAvailable || installed) return;
    const rememberPrompt = (event) => {
      event.preventDefault();
      setPrompt(event);
    };
    const hideInstall = () => setInstalled(true);
    window.addEventListener('beforeinstallprompt', rememberPrompt);
    window.addEventListener('appinstalled', hideInstall);
    return () => {
      window.removeEventListener('beforeinstallprompt', rememberPrompt);
      window.removeEventListener('appinstalled', hideInstall);
    };
  }, [installed]);

  async function install() {
    if (!prompt) return;
    try {
      const { outcome } = await prompt.prompt();
      if (outcome === 'accepted') setInstalled(true);
    } catch {
      // Fall back to the browser menu instructions.
    } finally {
      setPrompt(null);
    }
  }

  return {
    show: installationAvailable && !installed,
    install: prompt ? install : null,
  };
}
