import { useSyncExternalStore } from 'react';

const screens = new Set(['login', 'register', 'profile']);
const subscribe = callback => {
  window.addEventListener('hashchange', callback);
  return () => window.removeEventListener('hashchange', callback);
};
const snapshot = () => {
  const screen = window.location.hash.slice(1);
  return screens.has(screen) ? screen : 'dashboard';
};
export const navigate = screen => { window.location.hash = screen === 'dashboard' ? '' : screen; };
export default function useScreen() {
  return useSyncExternalStore(subscribe, snapshot, () => 'dashboard');
}
