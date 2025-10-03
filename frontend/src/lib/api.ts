// @ts-ignore
const BASE = import.meta.env.VITE_API_BASE?.replace(/\/$/, '') || '';

export interface RawGenerateResponse { [k: string]: any }

export async function postGenerate(file: File): Promise<RawGenerateResponse> {
  const form = new FormData();
  form.append('file', file, file.name);

  const res = await fetch(`${BASE}/generate`, {
    method: 'POST',
    body: form
  });

  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(`HTTP ${res.status} ${res.statusText} ${text}`);
  }

  const ct = res.headers.get('content-type') || '';
  if (ct.includes('application/json')) return await res.json();
  const rawText = await res.text();
  // Если пришёл текст — оборачиваем в объект
  try {
    return JSON.parse(rawText);
  } catch {
    return { raw: rawText };
  }
}

