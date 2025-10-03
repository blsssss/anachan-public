import React from 'react';
import { FileDrop } from './components/FileDrop';
import { UploadPanel } from './components/UploadPanel';
import { ResultArea } from './components/ResultArea';
import { MascotStage } from './components/MascotStage';
import { ThemeSwitch } from './components/ThemeSwitch';
import { useAnalysisStore } from './state/useAnalysisStore';
import { AnimatePresence, motion } from 'framer-motion';
import ErrorBoundary from './components/ErrorBoundary';

const App: React.FC = () => {
  const file = useAnalysisStore(s => s.file);
  const status = useAnalysisStore(s => s.status);

  const Fallback: React.FC = () => {
    const reset = useAnalysisStore(s => s.reset);
    return (
      <div className="min-h-screen grid place-items-center p-6">
        <div className="text-center space-y-4">
          <h2 className="text-xl font-semibold text-red-600 dark:text-red-400">Упс! Произошла ошибка интерфейса.</h2>
          <p className="text-slate-600 dark:text-slate-300">Попробуйте выбрать файл заново или сбросить состояние приложения.</p>
          <button onClick={reset} className="inline-flex items-center gap-2 rounded-lg bg-slate-900 text-white text-sm font-medium px-4 py-2 shadow hover:bg-slate-800 focus:outline-none focus:ring-2 focus:ring-fuchsia-400 focus:ring-offset-2 dark:focus:ring-offset-slate-900">Сбросить</button>
        </div>
      </div>
    );
  };

  return (
    <ErrorBoundary resetKeys={[file, status]} fallback={<Fallback />}>
      <div className="relative min-h-screen overflow-hidden">
      <header className="flex items-center justify-between px-6 py-4 max-w-7xl mx-auto">
        <h1 className="text-2xl font-semibold tracking-tight bg-clip-text text-transparent bg-gradient-to-r from-fuchsia-500 via-pink-500 to-violet-500">Anachan Log AI</h1>
        <div className="flex items-center gap-4">
          <ThemeSwitch />
        </div>
      </header>

      <main className="relative max-w-7xl mx-auto grid gap-10 lg:grid-cols-12 px-6 pb-28">
        <section className="lg:col-span-7 xl:col-span-6 space-y-8">
          <div className="space-y-4">
            <h2 className="text-4xl font-bold leading-tight tracking-tight">
              Загрузите логи
            </h2>
            <p className="text-slate-600 dark:text-slate-300 max-w-prose">
              Просто выберите файл и нажмите отправить
            </p>
          </div>
          <FileDrop />
          <UploadPanel />
          <AnimatePresence mode="wait">
            {status === 'success' && <ResultArea key="result" />}
          </AnimatePresence>
        </section>

        <aside className="lg:col-span-5 xl:col-span-6 relative">
          <MascotStage />
        </aside>
      </main>

      <footer className="absolute bottom-3 inset-x-0 text-center text-xs text-slate-500 dark:text-slate-400">
        респект всем нашим • {new Date().getFullYear()}
      </footer>

      <motion.div
        aria-hidden
        initial={{ opacity: 0 }}
        animate={{ opacity: 0.3 }}
        className="pointer-events-none fixed inset-0 bg-[radial-gradient(circle_at_30%_20%,rgba(236,72,153,0.18),transparent_60%)] dark:bg-[radial-gradient(circle_at_30%_20%,rgba(236,72,153,0.12),transparent_60%)]" />
    </div>
    </ErrorBoundary>
  );
};

export default App;

