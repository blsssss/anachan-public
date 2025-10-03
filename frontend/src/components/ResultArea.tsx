import React from 'react';
import { useAnalysisStore } from '../state/useAnalysisStore';
import { motion } from 'framer-motion';
const avatarUrl = new URL('./IMG_0536.PNG', import.meta.url).href;

function stripCodeFences(s: string): string {
  // remove markdown code fences like ```lang\n and trailing ```
  return s.replace(/```[\s\S]*?```/g, (m) => m.replace(/^```[a-zA-Z0-9]*\n?/, '').replace(/```$/, ''));
}

function smartTrimQuotes(s: string): string {
  const t = s.trim();
  if (!t) return t;
  const first = t[0];
  const last = t[t.length - 1];
  const pairs: Record<string, string> = { '"': '"', "'": "'", '`': '`' };
  if (pairs[first] && pairs[first] === last) {
    return t.slice(1, -1).trim();
  }
  return t;
}

function cleanText(input?: string): string {
  if (!input) return '';
  let s = input;
  s = stripCodeFences(s);
  s = smartTrimQuotes(s);
  // collapse excessive blank lines
  s = s.replace(/\n{3,}/g, '\n\n');
  return s.trim();
}

function mergeOutputs(a?: string, b?: string): string {
  const A = cleanText(a);
  const B = cleanText(b);
  if (!A && !B) return '';
  if (!A) return B;
  if (!B) return A;
  // If one contains the other, return the longer one
  if (A.includes(B)) return A;
  if (B.includes(A)) return B;
  // Merge by unique lines while preserving order
  const seen = new Set<string>();
  const lines: string[] = [];
  for (const line of (A + '\n' + B).split(/\r?\n/)) {
    const l = line.replace(/\s+$/,'');
    if (!seen.has(l)) {
      seen.add(l);
      lines.push(l);
    }
  }
  // Remove leading/trailing empty lines
  while (lines.length && lines[0].trim() === '') lines.shift();
  while (lines.length && lines[lines.length - 1].trim() === '') lines.pop();
  return lines.join('\n');
}

export const ResultArea: React.FC = () => {
  const result = useAnalysisStore(s => s.result);
  if (!result) return null;

  const localOut = result.localResponse?.output;
  const remoteOut = result.remoteResponse?.output;
  const fallbackRaw = typeof (result as any).raw === 'string' ? ((result as any).raw as string) : '';
  const mergedText = React.useMemo(() => {
    const merged = mergeOutputs(localOut, remoteOut);
    return merged || cleanText(fallbackRaw);
  }, [localOut, remoteOut, fallbackRaw]);
  const hasErrors = Array.isArray((result as any).errors) && (result as any).errors.length > 0;
  const hasStats = !!(result as any).stats;

  return (
    <motion.section
      initial={{ opacity: 0, y: 24 }}
      animate={{ opacity: 1, y: 0 }}
      className="relative mt-4"
    >
      <div className="rounded-2xl border border-slate-200/70 dark:border-slate-700/60 bg-white/60 dark:bg-slate-900/50 backdrop-blur px-5 py-6 shadow-sm">
        <div className="flex items-start gap-4">
          <img src={avatarUrl} alt="Ана чан" className="w-16 h-16 rounded-full object-cover ring-4 ring-fuchsia-500/40 ring-offset-2 ring-offset-white dark:ring-offset-slate-900 shadow-lg" />
          <div className="flex-1">
            <h3 className="text-lg font-semibold mb-4 bg-clip-text text-transparent bg-gradient-to-r from-fuchsia-500 to-violet-600">Результаты анализа</h3>
            {result.summary && (
              <p className="mb-4 text-sm text-slate-700 dark:text-slate-300 leading-relaxed">{result.summary}</p>
            )}
            <div className="space-y-4">
              {(result as any).error && (
                <div className="text-sm rounded-lg border border-red-300/60 bg-red-50 text-red-800 dark:bg-red-900/30 dark:text-red-200 dark:border-red-800/40 p-3">
                  {(result as any).error}
                </div>
              )}

              {mergedText && (
                <div className="text-sm max-h-96 overflow-auto rounded-lg p-4 bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700/50 text-slate-800 dark:text-slate-100 whitespace-pre-wrap break-words shadow-inner">
                  {mergedText}
                </div>
              )}

              {hasErrors && (
                <div className="text-sm">
                  <h4 className="font-medium text-slate-800 dark:text-slate-200 mb-1">Ошибки</h4>
                  <ul className="list-disc pl-5 space-y-1">
                    {(result as any).errors.map((e: any, i: number) => (
                      <li key={i} className="text-slate-700 dark:text-slate-300">
                        {e.line != null ? `Строка ${e.line}: ` : ''}{e.message}
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {hasStats && (
                <div className="text-xs text-slate-600 dark:text-slate-400 flex gap-4 flex-wrap">
                  <span>Строк: {(result as any).stats?.totalLines ?? '—'}</span>
                  <span>Ошибок: {(result as any).stats?.errorCount ?? '—'}</span>
                  <span>Предупреждений: {(result as any).stats?.warnCount ?? '—'}</span>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </motion.section>
  );
};

