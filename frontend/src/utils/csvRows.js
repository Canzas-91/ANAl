const separators = { comma: ',', semicolon: ';', tab: '\t' };
const trim = value => value.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, '');

// The server has already validated the CSV. Use its delimiter and trim policy
// to reconstruct the data tab directly from the original browser file.
export function readRows(text, delimiter) {
  const separator = separators[delimiter];
  if (!separator) throw new Error('Не удалось определить разделитель CSV.');
  const source = text.replace(/^\uFEFF/, '').replace(/\r\n/g, '\n');
  const rows = [];
  let row = [];
  let quoted = false;
  let start = 0;
  let readHeader = false;

  function record(end) {
    const field = source.slice(start, end);
    row.push(trim(field.startsWith('"') ? field.slice(1, -1).replaceAll('""', '"') : field));
    start = end + 1;
  }

  function finish() {
    if (row.some(Boolean)) {
      if (readHeader) rows.push(row);
      else readHeader = true;
    }
    row = [];
  }

  for (let i = 0; i < source.length; i++) {
    const char = source[i];
    if (char === '"') {
      if (quoted && source[i + 1] === '"') i++;
      else quoted = !quoted;
    } else if (!quoted && char === separator) {
      record(i);
    } else if (!quoted && (char === '\n' || char === '\r')) {
      record(i);
      finish();
    }
  }
  if (start < source.length || row.length) {
    record(source.length);
    finish();
  }
  return rows;
}
