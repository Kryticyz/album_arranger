const ALLOWED_AUDIO_TYPES = [
  'audio/mpeg',
  'audio/wav',
  'audio/x-wav',
  'audio/flac',
  'audio/x-flac',
  'audio/mp4',
  'audio/x-m4a',
];

const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'];

const MAX_SONG_SIZE = 100 * 1024 * 1024; // 100MB
const MAX_IMAGE_SIZE = 10 * 1024 * 1024; // 10MB

/**
 * Validate if file is a valid audio file
 */
export function validateAudioFile(file: File): { valid: boolean; error?: string } {
  if (file.size > MAX_SONG_SIZE) {
    return { valid: false, error: 'File too large (max 100MB)' };
  }

  if (!ALLOWED_AUDIO_TYPES.includes(file.type)) {
    return { valid: false, error: 'Invalid file type (must be MP3, WAV, FLAC, or M4A)' };
  }

  return { valid: true };
}

/**
 * Validate if file is a valid image file
 */
export function validateImageFile(file: File): { valid: boolean; error?: string } {
  if (file.size > MAX_IMAGE_SIZE) {
    return { valid: false, error: 'Image too large (max 10MB)' };
  }

  if (!ALLOWED_IMAGE_TYPES.includes(file.type)) {
    return { valid: false, error: 'Invalid image type (must be JPEG, PNG, or WebP)' };
  }

  return { valid: true };
}
