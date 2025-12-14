import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import type { Song } from '../../types/song';
import styles from './DraggableSongItem.module.scss';

interface DraggableSongItemProps {
  song: Song;
}

export default function DraggableSongItem({ song }: DraggableSongItemProps) {
  const { attributes, listeners, setNodeRef, transform, transition } = useSortable({
    id: song.id,
  });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners} className={styles.item}>
      <span className={styles.handle}>⋮⋮</span>
      <span className={styles.title}>{song.title}</span>
    </div>
  );
}
