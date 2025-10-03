import React, { useCallback } from 'react';
import { useDropzone } from 'react-dropzone';
import { useAnalysisStore } from '../state/useAnalysisStore';
import { motion } from 'framer-motion';

const ACCEPT = { 'text/plain': ['.log', '.txt'] };

export const FileDrop: React.FC = () => {
  const setFile = useAnalysisStore(s => s.setFile);
  const file = useAnalysisStore(s => s.file);
  const status = useAnalysisStore(s => s.status);

  const onDrop = useCallback((accepted: File[]) => {
    if (accepted?.[0]) {
      setFile(accepted[0]);
    }
  }, [setFile]);

  const { getRootProps, getInputProps, isDragActive, isDragReject } = useDropzone({
    onDrop,
    multiple: false,
    accept: ACCEPT,
    maxSize: 25 * 1024 * 1024 // 25MB
  });

  return (
    <motion.div
      {...getRootProps({ onAnimationStart: undefined })}
      className={[
        'group relative border-2 border-dashed rounded-xl px-6 py-10 cursor-pointer overflow-hidden',
        'transition backdrop-blur-sm bg-white/40 dark:bg-slate-900/40',
        'hover:border-fuchsia-400 dark:hover:border-fuchsia-500',
        isDragActive ? 'border-fuchsia-500 shadow-inner' : 'border-slate-300/70 dark:border-slate-600/60',
        isDragReject ? 'border-red-500' : ''
      ].join(' ')}
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
    >
      <input {...getInputProps()} aria-label="Выберите файл логов" />
      <div className="text-center space-y-3">
        <p className="text-sm uppercase tracking-wider font-semibold text-slate-500 dark:text-slate-400">Перетащите файл</p>
        <p className="text-lg font-medium">или нажмите чтобы выбрать</p>
        <p className="text-xs text-slate-500 dark:text-slate-400">поддержка .log / .txt &lt; 25MB</p>
        {file && (
          <p className="text-sm mt-4 text-fuchsia-600 dark:text-fuchsia-400 font-medium">
            Выбран: {file.name} ({(file.size / 1024).toFixed(1)} KB)
          </p>
        )}
        {status === 'uploading' && <p className="text-xs animate-pulse text-fuchsia-500">Отправка...</p>}
      </div>
      <div className="pointer-events-none absolute inset-0 opacity-0 group-hover:opacity-100 transition bg-[radial-gradient(circle_at_center,rgba(236,72,153,0.25),transparent_70%)]" />
    </motion.div>
  );
};

