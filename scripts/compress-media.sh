#!/usr/bin/env bash
# Script bantu untuk mengompres video background ukuran besar (misal 4K atau >300MB)
# menjadi MP4 1080p H.264 ringan (~8-10 Mbps), tanpa track audio, +faststart
# agar mulus saat playbackRate diubah & crossfade di browser.
#
# Penggunaan:
#   chmod +x scripts/compress-media.sh
#   ./scripts/compress-media.sh /path/ke/folder/video_mentah ./media

set -euo pipefail

INPUT_DIR="${1:-}"
OUTPUT_DIR="${2:-./media}"

if [[ -z "$INPUT_DIR" ]]; then
  echo "Usage: $0 <input_folder> [output_folder]"
  exit 1
fi

mkdir -p "$OUTPUT_DIR"

shopt -s nullglob
for file in "$INPUT_DIR"/*.mp4 "$INPUT_DIR"/*.MP4 "$INPUT_DIR"/*.mov "$INPUT_DIR"/*.MOV; do
  filename="$(basename "$file")"
  name="${filename%.*}"
  out="$OUTPUT_DIR/${name}.mp4"
  echo ">> Compressing: $filename -> $out"
  ffmpeg -y -i "$file" \
    -vf "scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2" \
    -c:v libx264 -preset fast -crf 20 -maxrate 10M -bufsize 20M \
    -pix_fmt yuv420p -an -movflags +faststart \
    "$out"
done

echo "Selesai! Semua video siap di: $OUTPUT_DIR"
