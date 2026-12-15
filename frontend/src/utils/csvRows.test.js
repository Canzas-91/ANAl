import assert from 'node:assert/strict';
import test from 'node:test';
import { readRows } from './csvRows.js';

test('uses the server delimiter and preserves quoted values', () => {
  const csv = '\ufeffName;Revenue, RUB\r\n"Moscow; center";" 1,5 "\r\n"Kazan ""East""\r\nOffice";2\r\n;\r\n';
  assert.deepEqual(readRows(csv, 'semicolon'), [
    ['Moscow; center', '1,5'],
    ['Kazan "East"\nOffice', '2'],
  ]);
});

test('handles blank records, leading blanks and legacy CR', () => {
  assert.deepEqual(readRows('\n\na,b\rfirst,\r,second\r\n , \r\n', 'comma'), [
    ['first', ''],
    ['', 'second'],
  ]);
});

test('handles tab-separated data and no final newline', () => {
  assert.deepEqual(readRows('title\tvalue\nexample\t""', 'tab'), [['example', '']]);
});
