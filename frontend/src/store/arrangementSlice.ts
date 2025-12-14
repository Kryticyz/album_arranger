import { createSlice, createAsyncThunk } from '@reduxjs/toolkit';
import { arrangementAPI } from '../services/api';
import type { Arrangement, CreateArrangementRequest, UpdateArrangementRequest } from '../types/arrangement';

interface ArrangementState {
  arrangements: Arrangement[];
  currentArrangement: Arrangement | null;
  loading: boolean;
  error: string | null;
}

const initialState: ArrangementState = {
  arrangements: [],
  currentArrangement: null,
  loading: false,
  error: null,
};

export const fetchArrangements = createAsyncThunk(
  'arrangements/fetchByAlbum',
  async (albumId: string) => {
    const response = await arrangementAPI.getByAlbum(albumId);
    return response.data;
  }
);

export const fetchArrangement = createAsyncThunk('arrangements/fetchOne', async (id: string) => {
  const response = await arrangementAPI.get(id);
  return response.data;
});

export const createArrangement = createAsyncThunk(
  'arrangements/create',
  async ({ albumId, data }: { albumId: string; data: CreateArrangementRequest }) => {
    const response = await arrangementAPI.create(albumId, data);
    return response.data;
  }
);

export const updateArrangement = createAsyncThunk(
  'arrangements/update',
  async ({ id, data }: { id: string; data: UpdateArrangementRequest }) => {
    const response = await arrangementAPI.update(id, data);
    return response.data;
  }
);

export const deleteArrangement = createAsyncThunk('arrangements/delete', async (id: string) => {
  await arrangementAPI.delete(id);
  return id;
});

const arrangementSlice = createSlice({
  name: 'arrangements',
  initialState,
  reducers: {
    clearError: (state) => {
      state.error = null;
    },
  },
  extraReducers: (builder) => {
    builder
      .addCase(fetchArrangements.pending, (state) => {
        state.loading = true;
        state.error = null;
      })
      .addCase(fetchArrangements.fulfilled, (state, action) => {
        state.loading = false;
        state.arrangements = action.payload;
      })
      .addCase(fetchArrangements.rejected, (state, action) => {
        state.loading = false;
        state.error = action.error.message || 'Failed to fetch arrangements';
      })
      .addCase(fetchArrangement.fulfilled, (state, action) => {
        state.currentArrangement = action.payload;
      })
      .addCase(createArrangement.fulfilled, (state, action) => {
        state.arrangements.unshift(action.payload);
      })
      .addCase(updateArrangement.fulfilled, (state, action) => {
        const index = state.arrangements.findIndex((arr) => arr.id === action.payload.id);
        if (index !== -1) {
          state.arrangements[index] = action.payload;
        }
        if (state.currentArrangement?.id === action.payload.id) {
          state.currentArrangement = action.payload;
        }
      })
      .addCase(deleteArrangement.fulfilled, (state, action) => {
        state.arrangements = state.arrangements.filter((arr) => arr.id !== action.payload);
      });
  },
});

export const { clearError } = arrangementSlice.actions;
export default arrangementSlice.reducer;
