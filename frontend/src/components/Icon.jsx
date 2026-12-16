export default function Icon({
  name,
  size = 20
}) {
  const paths = {
    grid: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
    chart: "M4 20V10m6 10V4m6 16v-7m5 7H2",
    file: "M14 2H5v20h14V7z M14 2v6h5 M8 12h8 M8 16h6",
    upload: "M12 16V3m-5 5 5-5 5 5 M4 15v6h16v-6",
    download: "M12 3v13m-5-5 5 5 5-5 M4 17v4h16v-4",
    check: "m5 12 4 4L19 6",
    help: "M9 8a3 3 0 0 1 6 0c0 3-3 2-3 5 M12 17v1",
    search: "M10 17a7 7 0 1 0 0-14 7 7 0 0 0 0 14m5-2 6 6",
    shield: "m12 2 9 4v6c0 6-9 10-9 10S3 18 3 12V6z",
    spark: "m12 3 2 6 7 3-7 2-2 7-2-7-7-2 7-3z",
    close: "m6 6 12 12M6 18 18 6",
    arrow: "m9 5 7 7-7 7"
  };
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={paths[name] || paths.chart} />
    </svg>;
}
