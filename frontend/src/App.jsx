import styles from "./App.module.css";
import HelpModal from "./components/HelpModal";
import Footer from "./components/Footer";
import DataTable from "./components/DataTable";
import CorrelationMatrix from "./components/CorrelationMatrix";
import ColumnTable from "./components/ColumnTable";
import DataQuality from "./components/DataQuality";
import DistributionChart from "./components/DistributionChart";
import Metrics from "./components/Metrics";
import AnalysisTabs from "./components/AnalysisTabs";
import DatasetHeader from "./components/DatasetHeader";
import ErrorNotice from "./components/ErrorNotice";
import UploadZone from "./components/UploadZone";
import PageHeading from "./components/PageHeading";
import Header from "./components/Header";
import Sidebar from "./components/Sidebar";
import { useMemo, useState } from "react";
import { analyze, correlation, demo, parseCSV } from "./analysis";
function App({ user, onAccount }) {
  const [data, setData] = useState(demo),
    [filename, setFilename] = useState("customers.csv"),
    [tab, setTab] = useState("Обзор"),
    [selected, setSelected] = useState("annual_income"),
    [query, setQuery] = useState(""),
    [page, setPage] = useState(0),
    [error, setError] = useState(""),
    [busy, setBusy] = useState(false),
    [help, setHelp] = useState(false),
    [isDemo, setIsDemo] = useState(true);
  const columns = useMemo(() => analyze(data), [data]);
  const numeric = columns.filter(c => c.numeric);
  const current = numeric.find(c => c.name === selected) || numeric[0];
  const missing = columns.reduce((s, c) => s + c.missing, 0),
    outliers = columns.reduce((s, c) => s + c.outliers, 0);
  const quality = 100 - missing / (data.rows.length * columns.length) * 100;
  const filtered = data.rows.filter(r => r.some(v => v.toLowerCase().includes(query.toLowerCase())));
  const shown = filtered.slice(page * 10, page * 10 + 10);
  async function upload(file) {
    if (!file) return;
    setError("");
    if (!/\.csv$/i.test(file.name)) {
      setError("Выберите файл в формате CSV.");
      return;
    }
    if (file.size > 10 * 1024 * 1024) {
      setError("Максимальный размер файла — 10 МБ.");
      return;
    }
    setBusy(true);
    try {
      const parsed = parseCSV(await file.text());
      setData(parsed);
      setFilename(file.name);
      setIsDemo(false);
      setPage(0);
      setQuery("");
      setTab("Обзор");
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }
  function download() {
    const report = {
      file: filename,
      rows: data.rows.length,
      columns: columns.map(column => { const result = { ...column }; delete result.values; return result; }),
      missing,
      outliers,
      correlations: numeric.map(a => ({
        column: a.name,
        values: numeric.map(b => ({
          column: b.name,
          value: correlation(data.rows, a.index, b.index)
        }))
      }))
    };
    const url = URL.createObjectURL(new Blob([JSON.stringify(report, null, 2)], {
      type: "application/json"
    }));
    const a = document.createElement("a");
    a.href = url;
    a.download = "autoeda-report.json";
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  function loadDemo() {
    setData(demo());
    setFilename("customers.csv");
    setIsDemo(true);
    setTab("Обзор");
    setPage(0);
    setQuery("");
  }
  return <div className={styles["app"]}>
      <Sidebar onOverview={() => setTab("Обзор")} onDemo={loadDemo} onHelp={() => setHelp(true)} />
      <div className={styles["main-shell"]}>
        <Header setHelp={setHelp} user={user} onAccount={onAccount} />
        <main className={styles["main"]}>
          <PageHeading />
          <UploadZone onUpload={upload} busy={busy} />
          {error && <ErrorNotice error={error} setError={setError} />}
          <DatasetHeader filename={filename} isDemo={isDemo} data={data} columns={columns} download={download} />
          <AnalysisTabs tab={tab} setTab={setTab} missing={missing} />
          <Metrics data={data} columns={columns} numeric={numeric} missing={missing} quality={quality} outliers={outliers} />
          {(tab === "Обзор" || tab === "Статистика") && <div className={styles["chart-grid"]}>
              <DistributionChart current={current} numeric={numeric} setSelected={setSelected} />
              <DataQuality quality={quality} data={data} columns={columns} missing={missing} />
            </div>}
          {(tab === "Обзор" || tab === "Статистика" || tab === "Пропуски" || tab === "Выбросы") && <ColumnTable tab={tab} columns={columns} filename={filename} data={data} />}
          {tab === "Корреляции" && <CorrelationMatrix numeric={numeric} data={data} />}
          {tab === "Данные" && <DataTable query={query} setQuery={setQuery} setPage={setPage} data={data} shown={shown} page={page} filtered={filtered} />}
          <Footer />
        </main>
      </div>
      {help && <HelpModal setHelp={setHelp} />}
    </div>;
}
export default App;
