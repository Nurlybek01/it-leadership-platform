import { Suspense, lazy, useState } from 'react'

// react-markdown подгружается только при открытии предпросмотра.
const Markdown = lazy(() => import('./Markdown').then((m) => ({ default: m.Markdown })))

export function MarkdownEditor({
  id,
  value,
  onChange,
  maxLength,
  placeholder,
  minHeightClass = 'min-h-60',
}: {
  id: string
  value: string
  onChange: (value: string) => void
  maxLength?: number
  placeholder?: string
  minHeightClass?: string
}) {
  const [preview, setPreview] = useState(false)
  return (
    <div>
      <div className="flex justify-end">
        <button
          className="rounded-md border border-brand-200 bg-white px-3 py-1.5 text-body-xs font-bold text-brand-700 hover:border-brand-400"
          onClick={() => setPreview((current) => !current)}
          type="button"
        >
          {preview ? 'Редактировать' : 'Предпросмотр'}
        </button>
      </div>
      {preview ? (
        <div className={`mt-2 ${minHeightClass} rounded-md border border-(--color-border) bg-white p-5`}>
          <Suspense fallback={<p className="text-body-sm text-ink-500">Загрузка…</p>}>
            {value.trim() ? <Markdown>{value}</Markdown> : <p className="text-body-sm text-ink-400">Текст пока пуст.</p>}
          </Suspense>
        </div>
      ) : (
        <textarea
          className={`mt-2 ${minHeightClass} w-full resize-y rounded-md border border-(--color-border) px-3 py-2.5 font-mono text-body-sm outline-none focus:border-brand-500`}
          id={id}
          maxLength={maxLength}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          value={value}
        />
      )}
    </div>
  )
}
