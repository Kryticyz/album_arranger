import { useState, useRef, useEffect } from 'react';
import type { Song } from '../../types/song';
import { songAPI } from '../../services/api';
import { songCache } from '../../services/cache';
import { formatDuration } from '../../utils/formatters';
import styles from './AudioPlayer.module.scss';

interface AudioPlayerProps {
  songs: Song[];
}

export default function AudioPlayer({ songs }: AudioPlayerProps) {
  const audioRef = useRef<HTMLAudioElement>(null);
  const [currentSongIndex, setCurrentSongIndex] = useState(0);
  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [audioUrl, setAudioUrl] = useState<string>('');

  const currentSong = songs[currentSongIndex];

  useEffect(() => {
    if (!currentSong) return;

    const loadSong = async () => {
      const cached = await songCache.getSong(currentSong.id);
      if (cached) {
        setAudioUrl(URL.createObjectURL(cached));
      } else {
        const url = songAPI.getStreamUrl(currentSong.id);
        setAudioUrl(url);

        // Cache in background
        fetch(url)
          .then((res) => res.blob())
          .then((blob) => songCache.cacheSong(currentSong.id, blob));
      }
    };

    loadSong();
  }, [currentSong]);

  const togglePlay = () => {
    if (audioRef.current) {
      if (isPlaying) {
        audioRef.current.pause();
      } else {
        audioRef.current.play();
      }
      setIsPlaying(!isPlaying);
    }
  };

  const handleTimeUpdate = () => {
    if (audioRef.current) {
      setCurrentTime(audioRef.current.currentTime);
    }
  };

  const handleLoadedMetadata = () => {
    if (audioRef.current) {
      setDuration(audioRef.current.duration);
    }
  };

  const handleSeek = (e: React.ChangeEvent<HTMLInputElement>) => {
    const time = parseFloat(e.target.value);
    if (audioRef.current) {
      audioRef.current.currentTime = time;
      setCurrentTime(time);
    }
  };

  const playNext = () => {
    if (currentSongIndex < songs.length - 1) {
      setCurrentSongIndex(currentSongIndex + 1);
      setIsPlaying(false);
    }
  };

  const playPrevious = () => {
    if (currentSongIndex > 0) {
      setCurrentSongIndex(currentSongIndex - 1);
      setIsPlaying(false);
    }
  };

  if (!currentSong) return <div>No songs to play</div>;

  return (
    <div className={styles.player}>
      <h3>Now Playing</h3>
      <div className={styles.songInfo}>
        <div className={styles.title}>{currentSong.title}</div>
        <div className={styles.index}>
          {currentSongIndex + 1} / {songs.length}
        </div>
      </div>

      <audio
        ref={audioRef}
        src={audioUrl}
        onTimeUpdate={handleTimeUpdate}
        onLoadedMetadata={handleLoadedMetadata}
        onEnded={playNext}
      />

      <div className={styles.controls}>
        <button onClick={playPrevious} disabled={currentSongIndex === 0}>
          ⏮
        </button>
        <button onClick={togglePlay} className={styles.playButton}>
          {isPlaying ? '⏸' : '▶'}
        </button>
        <button onClick={playNext} disabled={currentSongIndex === songs.length - 1}>
          ⏭
        </button>
      </div>

      <div className={styles.seekBar}>
        <span>{formatDuration(currentTime)}</span>
        <input
          type="range"
          min="0"
          max={duration || 0}
          value={currentTime}
          onChange={handleSeek}
          className={styles.slider}
        />
        <span>{formatDuration(duration)}</span>
      </div>
    </div>
  );
}
