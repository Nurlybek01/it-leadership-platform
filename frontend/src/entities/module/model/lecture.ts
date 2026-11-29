import { apiUrl } from '../../../shared/api/client'

export type AttachmentKind = 'video_file' | 'video_link' | 'file'

export type Attachment = {
  id: string
  kind: AttachmentKind
  title: string
  name: string
  size: number
  url: string
}

export type ModuleSummary = {
  id: string
  title: string
  description: string
  position: number
  published: boolean
  videoCount: number
  fileCount: number
  updatedAt: string
}

export type LectureModule = {
  id: string
  title: string
  description: string
  content: string
  position: number
  published: boolean
  updatedAt: string
  attachments: Attachment[]
}

export const VIDEO_ACCEPT = '.mp4,.m4v,.webm,.ogv,.mov'
export const FILE_ACCEPT = '.pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.txt,.zip,.png,.jpg,.jpeg'
export const MAX_VIDEO_BYTES = 500 * 1024 * 1024
export const MAX_FILE_BYTES = 50 * 1024 * 1024

export const isVideo = (attachment: Attachment) => attachment.kind !== 'file'

// Файлы отдаются бэкендом по подписанной относительной ссылке, embed-ссылки — абсолютные.
export const mediaSrc = (attachment: Attachment) =>
  attachment.kind === 'video_link' ? attachment.url : apiUrl(attachment.url)

export function formatSize(bytes: number) {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} КБ`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} МБ`
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} ГБ`
}

export function countLabel(count: number, forms: [string, string, string]) {
  const n = Math.abs(count) % 100
  const last = n % 10
  if (n > 10 && n < 20) return `${count} ${forms[2]}`
  if (last === 1) return `${count} ${forms[0]}`
  if (last >= 2 && last <= 4) return `${count} ${forms[1]}`
  return `${count} ${forms[2]}`
}
