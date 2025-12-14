import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useDispatch, useSelector } from 'react-redux';
import { DndContext, closestCenter, DragEndEvent } from '@dnd-kit/core';
import { SortableContext, verticalListSortingStrategy, arrayMove } from '@dnd-kit/sortable';
import { fetchSongsForAlbum } from '../../store/albumSlice';
import { createArrangement, updateArrangement, fetchArrangement } from '../../store/arrangementSlice';
import type { AppDispatch, RootState } from '../../store';
import Button from '../common/Button/Button';
import DraggableSongItem from './DraggableSongItem';
import AudioPlayer from './AudioPlayer';
import styles from './ArrangementEditor.module.scss';

export default function ArrangementEditor() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const dispatch = useDispatch<AppDispatch>();
  const { currentSongs } = useSelector((state: RootState) => state.albums);
  const { currentArrangement } = useSelector((state: RootState) => state.arrangements);
  const [name, setName] = useState('New Arrangement');
  const [songOrder, setSongOrder] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (id && id !== 'new-arrangement') {
      dispatch(fetchArrangement(id));
    }
  }, [id, dispatch]);

  useEffect(() => {
    if (currentArrangement && id !== 'new-arrangement') {
      setName(currentArrangement.name);
      setSongOrder(JSON.parse(currentArrangement.song_order));
    } else if (currentSongs.length > 0 && songOrder.length === 0) {
      setSongOrder(currentSongs.map((s) => s.id));
    }
  }, [currentArrangement, currentSongs, id]);

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;
    if (over && active.id !== over.id) {
      setSongOrder((items) => {
        const oldIndex = items.indexOf(active.id as string);
        const newIndex = items.indexOf(over.id as string);
        return arrayMove(items, oldIndex, newIndex);
      });
    }
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      if (id && id !== 'new-arrangement') {
        await dispatch(updateArrangement({ id, data: { name, song_order: songOrder } })).unwrap();
      } else {
        const albumId = new URLSearchParams(window.location.search).get('albumId');
        if (albumId) {
          await dispatch(createArrangement({ albumId, data: { name, song_order: songOrder } })).unwrap();
          navigate(`/albums/${albumId}`);
        }
      }
    } catch (error) {
      console.error('Failed to save arrangement:', error);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className={styles.editor}>
      <div className={styles.header}>
        <Button variant="secondary" onClick={() => navigate(-1)}>
          ← Back
        </Button>
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className={styles.nameInput}
        />
        <Button onClick={handleSave} disabled={saving || songOrder.length === 0}>
          {saving ? 'Saving...' : 'Save'}
        </Button>
      </div>

      <div className={styles.content}>
        <div className={styles.songList}>
          <h2>Song Order</h2>
          <DndContext collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
            <SortableContext items={songOrder} strategy={verticalListSortingStrategy}>
              {songOrder.map((songId) => {
                const song = currentSongs.find((s) => s.id === songId);
                return song ? <DraggableSongItem key={songId} song={song} /> : null;
              })}
            </SortableContext>
          </DndContext>
        </div>

        <div className={styles.player}>
          <AudioPlayer songs={currentSongs.filter((s) => songOrder.includes(s.id))} />
        </div>
      </div>
    </div>
  );
}
