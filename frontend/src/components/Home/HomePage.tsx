import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useDispatch, useSelector } from 'react-redux';
import { fetchAlbums, createAlbum } from '../../store/albumSlice';
import type { AppDispatch, RootState } from '../../store';
import Button from '../common/Button/Button';
import Modal from '../common/Modal/Modal';
import LoadingSpinner from '../common/LoadingSpinner/LoadingSpinner';
import AlbumCard from './AlbumCard';
import styles from './HomePage.module.scss';

export default function HomePage() {
  const dispatch = useDispatch<AppDispatch>();
  const navigate = useNavigate();
  const { albums, loading } = useSelector((state: RootState) => state.albums);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [albumName, setAlbumName] = useState('');
  const [creating, setCreating] = useState(false);

  useEffect(() => {
    dispatch(fetchAlbums());
  }, [dispatch]);

  const handleCreateAlbum = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!albumName.trim()) return;

    setCreating(true);
    try {
      const result = await dispatch(createAlbum(albumName.trim())).unwrap();
      setIsModalOpen(false);
      setAlbumName('');
      navigate(`/albums/${result.id}`);
    } catch (error) {
      console.error('Failed to create album:', error);
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1>My Albums</h1>
        <Button onClick={() => setIsModalOpen(true)}>Create Album</Button>
      </div>

      {loading ? (
        <div className={styles.loading}>
          <LoadingSpinner />
        </div>
      ) : albums.length === 0 ? (
        <div className={styles.empty}>
          <p>No albums yet. Create your first album to get started!</p>
        </div>
      ) : (
        <div className={styles.grid}>
          {albums.map((album) => (
            <AlbumCard key={album.id} album={album} />
          ))}
        </div>
      )}

      <Modal isOpen={isModalOpen} onClose={() => setIsModalOpen(false)} title="Create Album">
        <form onSubmit={handleCreateAlbum} className={styles.form}>
          <div className={styles.formGroup}>
            <label htmlFor="album-name">Album Name</label>
            <input
              id="album-name"
              type="text"
              value={albumName}
              onChange={(e) => setAlbumName(e.target.value)}
              placeholder="Enter album name..."
              autoFocus
              required
            />
          </div>
          <div className={styles.actions}>
            <Button type="button" variant="secondary" onClick={() => setIsModalOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={creating || !albumName.trim()}>
              {creating ? 'Creating...' : 'Create'}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
