import type { Attachment } from '../model/lecture'
import { mediaSrc } from '../model/lecture'

// Свой файл — нативный <video> (перемотка работает за счёт Range на бэкенде),
// YouTube/Vimeo — iframe с embed-адресом, который собран и проверен сервером.
export function VideoPlayer({
  attachment,
  onEnded,
}: {
  attachment: Attachment;
  onEnded?: () => void;
}) {
  if (attachment.kind === 'video_link') {
    return (
      <div className="aspect-video overflow-hidden rounded-lg bg-ink-950">
        <iframe
          allow="accelerometer; encrypted-media; picture-in-picture; fullscreen"
          allowFullScreen
          className="size-full border-0"
          loading="lazy"
          referrerPolicy="strict-origin-when-cross-origin"
          src={mediaSrc(attachment)}
          title={attachment.title}
        />
      </div>
    )
  }
  return (
    <video
      className="aspect-video w-full rounded-lg bg-black"
      controls
      preload="metadata"
      src={mediaSrc(attachment)}
      title={attachment.title}
      onEnded={onEnded}
    >
      Ваш браузер не поддерживает воспроизведение видео.
    </video>
  )
}
