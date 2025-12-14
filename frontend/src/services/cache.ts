import { openDB, DBSchema, IDBPDatabase } from 'idb';

interface SongCacheDB extends DBSchema {
  songs: {
    key: string;
    value: {
      id: string;
      blob: Blob;
      cachedAt: number;
    };
  };
}

class SongCacheService {
  private db: IDBPDatabase<SongCacheDB> | null = null;
  private readonly DB_NAME = 'song-cache';
  private readonly DB_VERSION = 1;

  async init(): Promise<void> {
    if (this.db) return;

    this.db = await openDB<SongCacheDB>(this.DB_NAME, this.DB_VERSION, {
      upgrade(db) {
        if (!db.objectStoreNames.contains('songs')) {
          db.createObjectStore('songs', { keyPath: 'id' });
        }
      },
    });
  }

  async cacheSong(songId: string, blob: Blob): Promise<void> {
    await this.init();
    await this.db!.put('songs', {
      id: songId,
      blob,
      cachedAt: Date.now(),
    });
  }

  async getSong(songId: string): Promise<Blob | null> {
    await this.init();
    const cached = await this.db!.get('songs', songId);
    return cached?.blob || null;
  }

  async removeSong(songId: string): Promise<void> {
    await this.init();
    await this.db!.delete('songs', songId);
  }

  async clearCache(): Promise<void> {
    await this.init();
    await this.db!.clear('songs');
  }

  async getAllCachedSongIds(): Promise<string[]> {
    await this.init();
    const keys = await this.db!.getAllKeys('songs');
    return keys;
  }

  async getCacheSize(): Promise<number> {
    await this.init();
    const all = await this.db!.getAll('songs');
    return all.reduce((total, item) => total + item.blob.size, 0);
  }
}

export const songCache = new SongCacheService();
