import axios from 'axios';
import type { Album, CreateAlbumRequest, UpdateAlbumRequest } from '../types/album';
import type { Song } from '../types/song';
import type { Arrangement, CreateArrangementRequest, UpdateArrangementRequest } from '../types/arrangement';

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Album API
export const albumAPI = {
  getAll: () => api.get<Album[]>('/albums'),
  get: (id: string) => api.get<Album>(`/albums/${id}`),
  create: (data: CreateAlbumRequest) => api.post<Album>('/albums', data),
  update: (id: string, data: UpdateAlbumRequest) => api.put<Album>(`/albums/${id}`, data),
  delete: (id: string) => api.delete(`/albums/${id}`),
  uploadCover: (id: string, file: File) => {
    const formData = new FormData();
    formData.append('cover', file);
    return api.post<Album>(`/albums/${id}/cover`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
};

// Song API
export const songAPI = {
  getByAlbum: (albumId: string) => api.get<Song[]>(`/albums/${albumId}/songs`),
  get: (id: string) => api.get<Song>(`/songs/${id}`),
  upload: (albumId: string, files: File[]) => {
    const formData = new FormData();
    files.forEach((file) => formData.append('files', file));
    return api.post<{ songs: Song[] }>(`/albums/${albumId}/songs`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
  getStreamUrl: (id: string) => `/api/songs/${id}/stream`,
  delete: (id: string) => api.delete(`/songs/${id}`),
};

// Arrangement API
export const arrangementAPI = {
  getByAlbum: (albumId: string) => api.get<Arrangement[]>(`/albums/${albumId}/arrangements`),
  get: (id: string) => api.get<Arrangement>(`/arrangements/${id}`),
  create: (albumId: string, data: CreateArrangementRequest) =>
    api.post<Arrangement>(`/albums/${albumId}/arrangements`, data),
  update: (id: string, data: UpdateArrangementRequest) =>
    api.put<Arrangement>(`/arrangements/${id}`, data),
  delete: (id: string) => api.delete(`/arrangements/${id}`),
};

export default api;
