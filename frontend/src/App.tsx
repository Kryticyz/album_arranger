import { Routes, Route } from 'react-router-dom';
import HomePage from './components/Home/HomePage';
import AlbumPage from './components/Album/AlbumPage';
import ArrangementEditor from './components/Arrangement/ArrangementEditor';
import Header from './components/Layout/Header';
import styles from './App.module.scss';

function App() {
  return (
    <div className={styles.app}>
      <Header />
      <main className={styles.main}>
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/albums/:id" element={<AlbumPage />} />
          <Route path="/arrangements/:id" element={<ArrangementEditor />} />
        </Routes>
      </main>
    </div>
  );
}

export default App;
