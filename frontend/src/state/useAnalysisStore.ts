import { create } from 'zustand';

export interface GenerateResponse {
  summary?: string;
  // Unified merged response from two models
  localResponse?: { output?: string };
  remoteResponse?: { output?: string };
  // Optional plain error from backend
  error?: string;
  // Optional structured details
  errors?: { line?: number; message: string }[];
  stats?: { totalLines?: number; errorCount?: number; warnCount?: number };
  raw?: any;
}

type Status = 'idle' | 'uploading' | 'success' | 'error';

interface AnalysisState {
  file: File | null;
  status: Status;
  result: GenerateResponse | null;
  setFile: (file: File | null) => void;
  setStatus: (s: Status) => void;
  setResult: (r: GenerateResponse | null) => void;
  reset: () => void;
}

export const useAnalysisStore = create<AnalysisState>((set) => ({
  file: null,
  status: 'idle',
  result: null,
  setFile: (file) => set({ file, status: 'idle', result: null }),
  setStatus: (status) => set({ status }),
  setResult: (result) => set({ result }),
  reset: () => set({ file: null, result: null, status: 'idle' })
}));

