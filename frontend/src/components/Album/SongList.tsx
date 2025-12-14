import type { Song } from '../../types/song';
import { formatFileSize, formatDuration } from '../../utils/formatters';
import styles from './SongList.module.scss';

interface SongListProps {
  songs: Song[];
}

export default function SongList({ songs }: SongListProps) {
  return (
    <div className={styles.list}>
      <h3>Uploaded Songs ({songs.length})</h3>
      <div className={styles.songs}>
        {songs.map((song) => (
          <div key={song.id} className={styles.songItem}>
            <div className={styles.songInfo}>
              <span className={styles.title}>{song.title}</span>
              <span className={styles.meta}>
                {formatFileSize(song.file_size)} • {formatDuration(song.duration)}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
