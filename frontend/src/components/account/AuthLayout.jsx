import Icon from '../Icon';
import styles from './AuthLayout.module.css';

export default function AuthLayout({ children }) {
  return (
    <div className={styles.layout}>
      <aside className={styles.story}>
        <a href="#" className={styles.brand}><span><Icon name="chart" size={24} /></span>AutoEDA</a>
        <div className={styles.storyBody}>
          <span className={styles.eyebrow}>ВАШ СЛЕДУЮЩИЙ ИНСАЙТ — БЛИЖЕ</span>
          <h1>В данных есть история.<br /><em>Давайте её найдём.</em></h1>
          <p>От первого CSV до ясных выводов — всё, что нужно для исследования данных, в одном пространстве.</p>
          <div className={styles.preview} aria-hidden="true">
            <div className={styles.previewTitle}><span>Распределение значений</span><span>annual_income</span></div>
            <div className={styles.bars}>{[18, 30, 45, 59, 78, 91, 100, 87, 72, 55, 39, 23].map((height, i) => <i key={i} style={{ height: `${height}%` }} />)}</div>
            <div className={styles.previewFooter}><span>Меньше рутины</span><span>Больше открытий</span></div>
          </div>
          <ul>{['Статистика и графики за секунды', 'Пропуски, выбросы и скрытые связи', 'Ваши CSV обрабатываются в браузере'].map(text => <li key={text}><Icon name="check" size={17} />{text}</li>)}</ul>
        </div>
        <div className={styles.storyFooter}>AutoEDA · Пространство для ваших открытий</div>
      </aside>
      <main className={styles.main}>
        <a className={styles.back} href="#">Вернуться к анализу</a>
        <div className={styles.content}>{children}</div>
        <p className={styles.footer}><Icon name="shield" size={16} />Исследуйте данные в своём темпе</p>
      </main>
    </div>
  );
}
