import { createSlice, createAsyncThunk, PayloadAction } from '@reduxjs/toolkit';
import { albumAPI, songAPI } from '../services/api';
import type { Album } from '../types/album';
import type { Song } from '../types/song';

interface AlbumState {
  albums: Album[];
  currentAlbum: Album | null;
  currentSongs: Song[];
  loading: boolean;
  error: string | null;
}

const initialState: AlbumState = {
  albums: [],
  currentAlbum: null,
  currentSongs: [],
  loading: false,
  error: null,
};

export const fetchAlbums = createAsyncThunk('albums/fetchAll', async () => {
  const response = await albumAPI.getAll();
  return response.data;
});

export const fetchAlbum = createAsyncThunk('albums/fetchOne', async (id: string) => {
  const response = await albumAPI.get(id);
  return response.data;
});

export const createAlbum = createAsyncThunk('albums/create', async (name: string) => {
  const response = await albumAPI.create({ name });
  return response.data;
});

export const deleteAlbum = createAsyncThunk('albums/delete', async (id: string) => {
  await albumAPI.delete(id);
  return id;
});

export const fetchSongsForAlbum = createAsyncThunk('albums/fetchSongs', async (albumId: string) => {
  const response = await songAPI.getByAlbum(albumId);
  return response.data;
});

const albumSlice = createSlice({
  name: 'albums',
  initialState,
  reducers: {
    clearError: (state) => {
      state.error = null;
    },
    setCurrentAlbum: (state, action: PayloadAction<Album | null>) => {
      state.currentAlbum = action.payload;
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(fetchAlbums.pending, (state) => {
        state.loading = true;
        state.error = null;
      })
      .addCase(fetchAlbums.fulfilled, (state, action) => {
        state.loading = false;
        state.albums = action.payload;
      })
      .addCase(fetchAlbums.rejected, (state, action) => {
        state.loading = false;
        state.error = action.error.message || 'Failed to fetch albums';
      })
      .addCase(fetchAlbum.fulfilled, (state, action) => {
        state.currentAlbum = action.payload;
      })
      .addCase(createAlbum.fulfilled, (state, action) => {
        state.albums.unshift(action.payload);
      })
      .addCase(deleteAlbum.fulfilled, (state, action) => {
        state.albums = state.albums.filter((album) => album.id !== action.payload);
      })
      .addCase(fetchSongsForAlbum.fulfilled, (state, action) => {
        state.currentSongs = action.payload;
      });
  },
});

export const { clearError, setCurrentAlbum } = albumSlice.actions;
export default albumSlice.reducer;
