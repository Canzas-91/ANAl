import { useRef, useState } from 'react';
import styles from "./UploadZone.module.css";
import Icon from './Icon';
export default function UploadZone({ onUpload, busy, onLogin }) {
  const input = useRef(null);
  const [delimiter, setDelimiter] = useState("auto");
  const [drag, setDrag] = useState(false);
  async function upload(file) {
    await onUpload(file, delimiter);
    if (input.current) input.current.value = "";
  }
  return <>
<input ref={input} type="file" accept=".csv,text/csv" hidden onChange={e => upload(e.target.files[0])} />
<section className={[styles["upload"], drag ? styles["drag"] : ""].join(" ")} onDragOver={e => {
    e.preventDefault();
    setDrag(true);
  }} onDragLeave={() => setDrag(false)} onDrop={e => {
    e.preventDefault();
    setDrag(false);
    upload(e.dataTransfer.files[0]);
  }}>
            <div className={styles["upload-icon"]}>
              <Icon name="upload" size={25} />
            </div>
            <div>
              <h2>
                {busy ? "Анализируем датасет…" : "Большие открытия начинаются с одного файла"}
              </h2>
              <p>
                Перетащите CSV сюда или выберите его на устройстве{" "}
                <span>· до 10 МБ</span>
              </p>
            </div>
            {!onLogin && <label className={styles.delimiter}>
              Разделитель CSV
              <select value={delimiter} disabled={busy} onChange={event => setDelimiter(event.target.value)}>
                <option value="auto">Авто</option>
                <option value="comma">Запятая</option>
                <option value="semicolon">Точка с запятой</option>
                <option value="tab">Табуляция</option>
              </select>
            </label>}
            <button className={styles["primary"]} disabled={busy} onClick={() => onLogin ? onLogin() : input.current.click()}>
              <Icon name="upload" size={17} />
              {onLogin ? "Войти для загрузки" : "Загрузить CSV"}
            </button>
          </section></>;
}
