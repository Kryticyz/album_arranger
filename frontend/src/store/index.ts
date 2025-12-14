import { configureStore } from '@reduxjs/toolkit';
import albumReducer from './albumSlice';
import arrangementReducer from './arrangementSlice';
import playerReducer from './playerSlice';

export const store = configureStore({
  reducer: {
    albums: albumReducer,
    arrangements: arrangementReducer,
    player: playerReducer,
  },
});

export type RootState = ReturnType<typeof store.getState>;
export type AppDispatch = typeof store.dispatch;
