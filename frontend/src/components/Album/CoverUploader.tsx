import { useState, useRef } from 'react';
import { useDispatch } from 'react-redux';
import { albumAPI } from '../../services/api';
import { fetchAlbum } from '../../store/albumSlice';
import type { AppDispatch } from '../../store';
import { validateImageFile } from '../../utils/validators';
import styles from './CoverUploader.module.scss';

interface CoverUploaderProps {
  albumId: string;
  currentCover?: string | null;
}

export default function CoverUploader({ albumId, currentCover }: CoverUploaderProps) {
  const dispatch = useDispatch<AppDispatch>();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const validation = validateImageFile(file);
    if (!validation.valid) {
      setError(validation.error || 'Invalid file');
      return;
    }

    setError(null);
    setUploading(true);

    try {
      await albumAPI.uploadCover(albumId, file);
      dispatch(fetchAlbum(albumId));

      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to upload cover');
    } finally {
      setUploading(false);
    }
  };

  return (
    <div className={styles.uploader}>
      <div className={styles.preview}>
        {currentCover ? (
          <img src={currentCover} alt="Album cover" />
        ) : (
          <div className={styles.placeholder}>No Cover</div>
        )}
      </div>
      <input
        ref={fileInputRef}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        onChange={handleFileChange}
        className={styles.fileInput}
        id="cover-upload"
      />
      <label htmlFor="cover-upload" className={styles.uploadButton}>
        {uploading ? 'Uploading...' : currentCover ? 'Change Cover' : 'Upload Cover'}
      </label>
      {error && <div className={styles.error}>{error}</div>}
    </div>
  );
}
