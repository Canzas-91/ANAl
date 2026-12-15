import { readRows } from './csvRows';

self.onmessage = async ({ data: { file, delimiter } }) => {
  try {
    self.postMessage({ rows: readRows(await file.text(), delimiter) });
  } catch {
    self.postMessage({ error: 'Не удалось прочитать исходный файл в браузере.' });
  }
};
