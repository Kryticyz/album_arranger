import { useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useDispatch, useSelector } from 'react-redux';
import { fetchAlbum, fetchSongsForAlbum } from '../../store/albumSlice';
import { fetchArrangements } from '../../store/arrangementSlice';
import type { AppDispatch, RootState } from '../../store';
import Button from '../common/Button/Button';
import LoadingSpinner from '../common/LoadingSpinner/LoadingSpinner';
import SongUploader from './SongUploader';
import CoverUploader from './CoverUploader';
import SongList from './SongList';
import styles from './AlbumPage.module.scss';

export default function AlbumPage() {
  const { id } = useParams<{ id: string }>();
  const dispatch = useDispatch<AppDispatch>();
  const navigate = useNavigate();
  const { currentAlbum, currentSongs, loading } = useSelector((state: RootState) => state.albums);
  const { arrangements } = useSelector((state: RootState) => state.arrangements);

  useEffect(() => {
    if (id) {
      dispatch(fetchAlbum(id));
      dispatch(fetchSongsForAlbum(id));
      dispatch(fetchArrangements(id));
    }
  }, [id, dispatch]);

  if (loading || !currentAlbum) {
    return (
      <div className={styles.loading}>
        <LoadingSpinner />
      </div>
    );
  }

  const handleCreateArrangement = () => {
    if (currentSongs.length === 0) {
      alert('Please upload some songs first');
      return;
    }
    // Navigate to arrangement editor with a new arrangement
    navigate(`/albums/${id}/new-arrangement`);
  };

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <Button variant="secondary" onClick={() => navigate('/')}>
          ← Back to Albums
        </Button>
        <h1>{currentAlbum.name}</h1>
      </div>

      <div className={styles.content}>
        <div className={styles.section}>
          <h2>Album Cover</h2>
          <CoverUploader albumId={currentAlbum.id} currentCover={currentAlbum.cover_image_path} />
        </div>

        <div className={styles.section}>
          <h2>Songs</h2>
          <SongUploader albumId={currentAlbum.id} />
          {currentSongs.length > 0 && <SongList songs={currentSongs} />}
        </div>

        <div className={styles.section}>
          <h2>Arrangements</h2>
          <Button onClick={handleCreateArrangement} disabled={currentSongs.length === 0}>
            Create New Arrangement
          </Button>
          {arrangements.length > 0 && (
            <div className={styles.arrangementsList}>
              {arrangements.map((arr) => (
                <div key={arr.id} className={styles.arrangementCard}>
                  <h3>{arr.name}</h3>
                  <Button size="small" onClick={() => navigate(`/arrangements/${arr.id}`)}>
                    Edit
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
