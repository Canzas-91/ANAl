export const number = (value) =>
  value !== "" && Number.isFinite(Number(value.replace(",", ".")))
    ? Number(value.replace(",", "."))
    : null;
const quantile = (a, p) => {
  const i = (a.length - 1) * p;
  return a[Math.floor(i)] + (a[Math.ceil(i)] - a[Math.floor(i)]) * (i % 1);
};
export function analyze({ headers, rows }) {
  return headers.map((name, i) => {
    const present = rows.map((r) => r[i]).filter((v) => v !== "");
    const values = present.map(number);
    const numeric = present.length > 0 && values.every((v) => v !== null);
    const sorted = numeric ? [...values].sort((a, b) => a - b) : [];
    const q1 = numeric ? quantile(sorted, 0.25) : 0,
      q3 = numeric ? quantile(sorted, 0.75) : 0;
    return {
      name,
      index: i,
      numeric,
      missing: rows.length - present.length,
      unique: new Set(present).size,
      values: sorted,
      mean: numeric ? values.reduce((a, b) => a + b, 0) / values.length : null,
      median: numeric ? quantile(sorted, 0.5) : null,
      min: sorted[0],
      max: sorted.at(-1),
      outliers: numeric
        ? values.filter(
            (v) => v < q1 - 1.5 * (q3 - q1) || v > q3 + 1.5 * (q3 - q1),
          ).length
        : 0,
    };
  });
}
export function correlation(rows, a, b) {
  const pairs = rows
    .map((r) => [number(r[a]), number(r[b])])
    .filter((p) => p.every((v) => v !== null));
  if (pairs.length < 2) return null;
  const x = pairs.reduce((s, p) => s + p[0], 0) / pairs.length,
    y = pairs.reduce((s, p) => s + p[1], 0) / pairs.length;
  const cov = pairs.reduce((s, p) => s + (p[0] - x) * (p[1] - y), 0),
    div = Math.sqrt(
      pairs.reduce((s, p) => s + (p[0] - x) ** 2, 0) *
        pairs.reduce((s, p) => s + (p[1] - y) ** 2, 0),
    );
  return div ? cov / div : null;
}
export function demo() {
  return {
    headers: [
      "customer_id",
      "age",
      "annual_income",
      "spending_score",
      "city",
      "membership",
    ],
    rows: Array.from({ length: 240 }, (_, i) => [
      String(1001 + i),
      i % 29 === 0 ? "" : String(20 + ((i * 7) % 46)),
      String(i % 53 === 0 ? 185000 : 25000 + ((i * 1739) % 65000)),
      String(15 + ((i * 13) % 85)),
      i % 19 === 0
        ? ""
        : ["Москва", "Санкт-Петербург", "Казань", "Екатеринбург"][i % 4],
      ["Standard", "Premium", "Standard"][i % 3],
    ]),
  };
}
