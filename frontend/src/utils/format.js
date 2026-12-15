export const fmt = v => v == null ? "—" : new Intl.NumberFormat("ru-RU", {
  maximumFractionDigits: 2
}).format(v);
