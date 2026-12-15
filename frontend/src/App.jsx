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
import { useEffect, useMemo, useRef, useState } from "react";
import { analyze, correlation, demo } from "./analysis";
import { api } from "./api";

function App({ user, csrf, onAccount }) {
  const [demoData] = useState(demo);
  const [uploadResult, setUploadResult] = useState(null);
  const [localTable, setLocalTable] = useState(null);
  const [tab, setTab] = useState("Обзор");
  const [selected, setSelected] = useState("annual_income");
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [help, setHelp] = useState(false);
  const uploadRequest = useRef(null);
  useEffect(() => () => uploadRequest.current?.abort(), []);

  useEffect(() => {
    if (tab !== "Данные" || !uploadResult || localTable?.upload === uploadResult) return;
    const worker = new Worker(new URL("./utils/csvRows.worker.js", import.meta.url), { type: "module" });
    worker.onmessage = ({ data: { rows, error } }) => {
      const expected = uploadResult.report.rows;
      setLocalTable({
        upload: uploadResult,
        rows: rows?.length === expected ? rows : undefined,
        error: error ?? (rows?.length !== expected ? "Показан предпросмотр. Исходные строки не удалось прочитать в браузере." : ""),
      });
    };
    worker.onerror = () => setLocalTable({
      upload: uploadResult, error: "Не удалось открыть таблицу целиком."
    });
    worker.postMessage({ file: uploadResult.file, delimiter: uploadResult.delimiter });
    return () => worker.terminate();
  }, [tab, uploadResult, localTable]);

  const demoColumns = useMemo(() => analyze(demoData), [demoData]);
  const data = uploadResult?.data ?? demoData;
  const parsedTable = localTable?.upload === uploadResult ? localTable : null;
  const tableRows = parsedTable?.rows ?? data.rows;
  const filename = uploadResult?.filename ?? "customers.csv";
  const report = uploadResult?.report;
  const rowCount = report?.rows ?? demoData.rows.length;
  const columns = report?.columns ?? demoColumns;
  const numeric = useMemo(() => columns.filter(column => column.numeric), [columns]);
  const current = numeric.find(column => column.name === selected) || numeric[0];
  const missing = report?.missing ?? columns.reduce((total, column) => total + column.missing, 0);
  const outliers = report?.outliers ?? columns.reduce((total, column) => total + column.outliers, 0);
  const quality = 100 - missing / (rowCount * columns.length) * 100;
  const filtered = useMemo(() => {
    const term = query.toLowerCase();
    return term ? tableRows.filter(row => row.some(value => value.toLowerCase().includes(term))) : tableRows;
  }, [tableRows, query]);
  const shown = filtered.slice(page * 10, page * 10 + 10);

  function resetView() {
    setTab("Обзор");
    setPage(0);
    setQuery("");
  }

  async function upload(file, delimiter) {
    if (!file) return;
    if (!user || !csrf) {
      onAccount();
      return;
    }
    setError("");
    if (!/\.csv$/i.test(file.name)) {
      setError("Выберите файл в формате CSV.");
      return;
    }
    if (file.size > 10 * 1024 * 1024) {
      setError("Максимальный размер файла — 10 МБ.");
      return;
    }
    uploadRequest.current?.abort();
    const controller = new AbortController();
    uploadRequest.current = controller;
    setBusy(true);
    try {
      const result = await api.analyze(file, delimiter, csrf, controller.signal);
      if (controller.signal.aborted) return;
      setLocalTable(null);
      setUploadResult({ ...result, file, filename: file.name });
      resetView();
    } catch (failure) {
      if (!controller.signal.aborted) setError(failure.message);
    } finally {
      if (uploadRequest.current === controller) {
        uploadRequest.current = null;
        setBusy(false);
      }
    }
  }

  function download() {
    const exportReport = report ?? {
      rows: data.rows.length,
      columns: columns.map(({ values, ...column }) => {
        if (values.length) return column;
        return { ...column, min: null, max: null };
      }),
      missing,
      outliers,
      correlations: numeric.map(a => ({
        column: a.name,
        values: numeric.map(b => ({ column: b.name, value: correlation(data.rows, a.index, b.index) }))
      }))
    };
    const blob = new Blob([JSON.stringify({ file: filename, ...exportReport }, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = "autoeda-report.json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  function loadDemo() {
    uploadRequest.current?.abort();
    uploadRequest.current = null;
    setBusy(false);
    setError("");
    setLocalTable(null);
    setUploadResult(null);
    resetView();
  }
  return <div className={styles["app"]}>
      <Sidebar onOverview={() => setTab("Обзор")} onDemo={loadDemo} onHelp={() => setHelp(true)} />
      <div className={styles["main-shell"]}>
        <Header setHelp={setHelp} user={user} onAccount={onAccount} />
        <main className={styles["main"]}>
          <PageHeading />
          <UploadZone onUpload={upload} busy={busy} onLogin={user ? undefined : onAccount} />
          {error && <ErrorNotice error={error} setError={setError} />}
          <DatasetHeader filename={filename} isDemo={!uploadResult} rowCount={rowCount} columns={columns} download={download} />
          <AnalysisTabs tab={tab} setTab={setTab} missing={missing} />
          <Metrics rowCount={rowCount} columns={columns} numeric={numeric} missing={missing} quality={quality} outliers={outliers} />
          {(tab === "Обзор" || tab === "Статистика") && <div className={styles["chart-grid"]}>
              <DistributionChart current={current} numeric={numeric} setSelected={setSelected} />
              <DataQuality quality={quality} rowCount={rowCount} columns={columns} missing={missing} />
            </div>}
          {(tab === "Обзор" || tab === "Статистика" || tab === "Пропуски" || tab === "Выбросы") && <ColumnTable tab={tab} columns={columns} filename={filename} rowCount={rowCount} />}
          {tab === "Корреляции" && <CorrelationMatrix numeric={numeric} data={data} correlations={report?.correlations} />}
          {tab === "Данные" && <DataTable query={query} setQuery={setQuery} setPage={setPage} data={data}
            shown={shown} page={page} filtered={filtered} preview={Boolean(uploadResult && !parsedTable?.rows)}
            previewMessage={parsedTable?.error || "Открываем исходные строки в браузере…"} />}
          <Footer />
        </main>
      </div>
      {help && <HelpModal setHelp={setHelp} />}
    </div>;
}
export default App;
