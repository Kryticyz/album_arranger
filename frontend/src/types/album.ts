export interface Album {
  id: string;
  name: string;
  cover_image_path?: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateAlbumRequest {
  name: string;
}

export interface UpdateAlbumRequest {
  name?: string;
}
