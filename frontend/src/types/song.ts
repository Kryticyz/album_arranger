export interface Song {
  id: string;
  album_id: string;
  title: string;
  file_size: number;
  duration?: number;
  mime_type: string;
  created_at: string;
}
