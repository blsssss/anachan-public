import React from 'react';
import { useAnalysisStore } from '../state/useAnalysisStore';
import { motion } from 'framer-motion';
import { postGenerate } from '../lib/api';

export const UploadPanel: React.FC = () => {
  const file = useAnalysisStore(s => s.file);
  const setStatus = useAnalysisStore(s => s.setStatus);
  const setResult = useAnalysisStore(s => s.setResult);
  const status = useAnalysisStore(s => s.status);

  const canSend = file && status !== 'uploading';

  const handleSend = async () => {
    if (!file) return;
    setStatus('uploading');
    try {
      const res = await postGenerate(file);
      setResult(res);
      setStatus('success');
    } catch (e) {
      console.error(e);
      setStatus('error');
    }
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 14 }}
      animate={{ opacity: 1, y: 0 }}
      className="flex items-center gap-4"
    >
      <button
        onClick={handleSend}
        disabled={!canSend}
        className="relative inline-flex items-center gap-2 rounded-lg bg-gradient-to-r from-fuchsia-500 to-violet-600 text-white text-sm font-medium px-6 py-3 shadow hover:from-fuchsia-400 hover:to-violet-500 disabled:opacity-40 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-fuchsia-400 focus:ring-offset-2 dark:focus:ring-offset-slate-900"
      >
        {status === 'uploading' ? 'Отправка...' : 'Отправить'}
      </button>
      {status === 'error' && <p className="text-sm text-red-500">Ошибка загрузки</p>}
      {status === 'success' && <p className="text-sm text-emerald-600 dark:text-emerald-400">Готово</p>}
    </motion.div>
  );
};

