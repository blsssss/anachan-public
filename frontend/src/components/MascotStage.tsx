import React, { useState } from 'react';
import { motion } from 'framer-motion';
import mascot from './IMG_0519.PNG';

export const MascotStage: React.FC = () => {
  const [loaded, setLoaded] = useState(false);

  return (
    <div className="sticky top-10 hidden lg:block">
      <motion.div
        initial={{ opacity: 0, y: 40 }}
        animate={{ opacity: 1, y: 0, transition: { duration: 0.9, ease: 'easeOut' } }}
        className="relative group"
      >
        {/* Анимированный сине-розовый градиентный фон */}
        <div className="absolute -inset-6 rounded-3xl opacity-60 group-hover:opacity-80 transition [background:linear-gradient(120deg,#1d4ed8,#6366f1,#ec4899,#db2777)] bg-[length:300%_300%] animate-gradient-slow blur-3xl" />

        <div className="relative rounded-3xl overflow-hidden shadow-2xl ring-1 ring-slate-200/50 dark:ring-slate-700/60 backdrop-blur">
          {!loaded && (
            <div className="absolute inset-0 animate-pulse grid place-items-center bg-slate-800/40 text-slate-300 text-xs font-mono">
              Загрузка...
            </div>
          )}
          <motion.img
            src={mascot}
            alt="mascot"
            onLoad={() => setLoaded(true)}
            initial={{ scale: 1.04, opacity: 0 }}
            animate={{ scale: 1, opacity: 1, transition: { duration: 0.9, ease: 'easeOut' } }}
            className="w-full h-auto object-cover select-none pointer-events-none"
            draggable={false}
            loading="lazy"
          />
        </div>
      </motion.div>
    </div>
  );
};
