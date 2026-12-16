import styles from "./AnalysisTabs.module.css";
const tabs = ["Обзор", "Статистика", "Пропуски", "Выбросы", "Корреляции", "Данные"];
export default function AnalysisTabs({
  tab,
  setTab,
  missing
}) {
  return <div className={styles["tabs"]} role="tablist" aria-label="Разделы анализа">
            {tabs.map(t => <button role="tab" aria-selected={tab === t} className={tab === t ? styles["selected"] : ""} key={t} onClick={() => setTab(t)}>
                {t}
                {t === "Пропуски" && <span>{missing}</span>}
              </button>)}
          </div>;
}
