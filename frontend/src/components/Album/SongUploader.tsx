import { useState, useRef } from 'react';
import { useDispatch } from 'react-redux';
import { songAPI } from '../../services/api';
import { songCache } from '../../services/cache';
import { fetchSongsForAlbum } from '../../store/albumSlice';
import type { AppDispatch } from '../../store';
import { validateAudioFile } from '../../utils/validators';
import Button from '../common/Button/Button';
import styles from './SongUploader.module.scss';

interface SongUploaderProps {
  albumId: string;
}

export default function SongUploader({ albumId }: SongUploaderProps) {
  const dispatch = useDispatch<AppDispatch>();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = Array.from(e.target.files || []);
    if (files.length === 0) return;

    setError(null);
    setUploading(true);

    try {
      // Validate all files
      for (const file of files) {
        const validation = validateAudioFile(file);
        if (!validation.valid) {
          throw new Error(validation.error);
        }
      }

      // Upload files
      const response = await songAPI.upload(albumId, files);

      // Cache uploaded songs
      for (let i = 0; i < files.length; i++) {
        const song = response.data.songs[i];
        await songCache.cacheSong(song.id, files[i]);
      }

      // Refresh song list
      dispatch(fetchSongsForAlbum(albumId));

      // Reset file input
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    } catch (err: any) {
      setError(err.response?.data?.error || err.message || 'Failed to upload songs');
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className={styles.uploader}>
      <input
        ref={fileInputRef}
        type="file"
        accept="audio/*"
        multiple
        onChange={handleFileChange}
        className={styles.fileInput}
        id="song-upload"
      />
      <label htmlFor="song-upload" className={styles.uploadArea}>
        <div className={styles.uploadContent}>
          <div className={styles.uploadIcon}>♫</div>
          <p>
            {uploading ? 'Uploading...' : 'Click to upload songs or drag and drop'}
          </p>
          <p className={styles.hint}>MP3, WAV, FLAC, M4A (max 100MB each)</p>
        </div>
      </label>
      {error && <div className={styles.error}>{error}</div>}
    </div>
  );
}
