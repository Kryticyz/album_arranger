export interface Arrangement {
  id: string;
  album_id: string;
  name: string;
  song_order: string; // JSON array of song IDs
  created_at: string;
  updated_at: string;
}

export interface CreateArrangementRequest {
  name: string;
  song_order: string[];
}

export interface UpdateArrangementRequest {
  name?: string;
  song_order?: string[];
}
