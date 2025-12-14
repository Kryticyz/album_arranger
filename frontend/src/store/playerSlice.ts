import { createSlice, PayloadAction } from '@reduxjs/toolkit';

interface PlayerState {
  currentSongId: string | null;
  isPlaying: boolean;
  currentTime: number;
  duration: number;
  volume: number;
}

const initialState: PlayerState = {
  currentSongId: null,
  isPlaying: false,
  currentTime: 0,
  duration: 0,
  volume: 0.7,
};

const playerSlice = createSlice({
  name: 'player',
  initialState,
  reducers: {
    setCurrentSong: (state, action: PayloadAction<string | null>) => {
      state.currentSongId = action.payload;
      state.currentTime = 0;
    },
    setPlaying: (state, action: PayloadAction<boolean>) => {
      state.isPlaying = action.payload;
    },
    setCurrentTime: (state, action: PayloadAction<number>) => {
      state.currentTime = action.payload;
    },
    setDuration: (state, action: PayloadAction<number>) => {
      state.duration = action.payload;
    },
    setVolume: (state, action: PayloadAction<number>) => {
      state.volume = action.payload;
    },
    reset: (state) => {
      state.currentSongId = null;
      state.isPlaying = false;
      state.currentTime = 0;
      state.duration = 0;
    },
  },
});

export const { setCurrentSong, setPlaying, setCurrentTime, setDuration, setVolume, reset } =
  playerSlice.actions;
export default playerSlice.reducer;
