import React, { useEffect, useState } from 'react';
import { motion } from 'framer-motion';

export const ThemeSwitch: React.FC = () => {
  const getPreferred = () => {
    if (typeof window === 'undefined') return 'light';
    const saved = localStorage.getItem('theme');
    if (saved === 'dark' || saved === 'light') return saved;
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  };

  const [theme, setTheme] = useState<'light' | 'dark'>(() => getPreferred());

  useEffect(() => {
    const root = document.documentElement;
    if (theme === 'dark') root.classList.add('dark'); else root.classList.remove('dark');
    localStorage.setItem('theme', theme);
  }, [theme]);

  const toggle = () => setTheme(t => (t === 'dark' ? 'light' : 'dark'));

  return (
    <button
      onClick={toggle}
      role="switch"
      aria-checked={theme === 'dark'}
      aria-label="Переключить тему"
      className={`relative w-12 h-7 rounded-full transition-colors duration-300 flex items-center px-1 cursor-pointer select-none shadow-inner border border-slate-300 dark:border-slate-600 overflow-hidden
        ${theme === 'dark' ? 'bg-slate-800' : 'bg-slate-200'}
        ${theme === 'dark' ? 'justify-end' : 'justify-start'}`}
    >
      {/* Свет / тьма фон градиент (тонкая полоска подсветки) */}
      <span className="pointer-events-none absolute inset-0 bg-gradient-to-r from-fuchsia-500/20 via-transparent to-violet-600/20 dark:from-fuchsia-500/30 dark:to-violet-600/30" />
      <motion.span
        layout
        transition={{ type: 'spring', stiffness: 400, damping: 30 }}
        className={`relative z-10 w-5 h-5 rounded-full shadow-md
          ${theme === 'dark' ? 'bg-gradient-to-br from-violet-500 to-fuchsia-500' : 'bg-white'}
        `}
      />
    </button>
  );
};
