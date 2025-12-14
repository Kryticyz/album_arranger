import { useNavigate } from 'react-router-dom';
import type { Album } from '../../types/album';
import { formatDate } from '../../utils/formatters';
import styles from './AlbumCard.module.scss';

interface AlbumCardProps {
  album: Album;
}

export default function AlbumCard({ album }: AlbumCardProps) {
  const navigate = useNavigate();

  return (
    <div className={styles.card} onClick={() => navigate(`/albums/${album.id}`)}>
      <div className={styles.cover}>
        {album.cover_image_path ? (
          <img src={album.cover_image_path} alt={album.name} />
        ) : (
          <div className={styles.placeholder}>No Cover</div>
        )}
      </div>
      <div className={styles.info}>
        <h3 className={styles.title}>{album.name}</h3>
        <p className={styles.date}>{formatDate(album.created_at)}</p>
      </div>
    </div>
  );
}
