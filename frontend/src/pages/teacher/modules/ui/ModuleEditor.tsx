import { Suspense, lazy, useRef, useState } from "react";
import type { FormEvent } from "react";
import {
  FILE_ACCEPT,
  MAX_FILE_BYTES,
  MAX_VIDEO_BYTES,
  VIDEO_ACCEPT,
  formatSize,
  isVideo,
  mediaSrc,
  type Attachment,
  type LectureModule,
} from "../../../../entities/module/model/lecture";
import { VideoPlayer } from "../../../../entities/module/ui/VideoPlayer";
import { api, uploadFile } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { Icon } from "../../../../shared/ui/Icon";

// react-markdown подгружается только при открытии предпросмотра.
const Markdown = lazy(() =>
  import("../../../../shared/ui/Markdown").then((m) => ({ default: m.Markdown })),
);

const inputClass =
  "mt-2 w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500";
const labelClass = "block text-body-sm font-semibold text-ink-700";
const secondaryButton =
  "rounded-md border border-brand-200 bg-white px-3 py-2 text-body-xs font-bold text-brand-700 hover:border-brand-400 disabled:cursor-not-allowed disabled:opacity-50";

const errorText = (error: unknown) =>
  error instanceof Error ? error.message : "Неизвестная ошибка";

export function ModuleEditor({
  moduleId,
  onBack,
}: {
  moduleId: string | null;
  onBack: () => void;
}) {
  const { data, error, loading } = useApiData<LectureModule>(
    moduleId ? `/api/modules/${moduleId}` : "",
  );

  if (moduleId && loading) {
    return (
      <p className="mt-8 text-body-sm text-ink-500" role="status">
        Загружаем модуль…
      </p>
    );
  }
  if (moduleId && !data) {
    return (
      <div className="mt-8">
        <p className="text-body-sm text-red-600" role="alert">
          {error ?? "Модуль не найден"}
        </p>
        <button className={`mt-4 ${secondaryButton}`} onClick={onBack}>
          Назад к списку
        </button>
      </div>
    );
  }
  return <EditorForm initial={data ?? null} onBack={onBack} />;
}

function EditorForm({
  initial,
  onBack,
}: {
  initial: LectureModule | null;
  onBack: () => void;
}) {
  const [module, setModule] = useState(initial);
  const [title, setTitle] = useState(initial?.title ?? "");
  const [description, setDescription] = useState(initial?.description ?? "");
  const [content, setContent] = useState(initial?.content ?? "");
  const [published, setPublished] = useState(initial?.published ?? false);
  const [preview, setPreview] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState("");

  const touch = (setter: (value: string) => void) => (event: { target: { value: string } }) => {
    setter(event.target.value);
    setSaved(false);
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setError("");
    setSaved(false);
    try {
      const body = { title, description, content, published };
      const result = module
        ? await api<LectureModule>(`/api/modules/${module.id}`, { method: "PUT", body })
        : await api<LectureModule>("/api/modules", { method: "POST", body });
      setModule(result);
      setSaved(true);
    } catch (requestError) {
      setError(errorText(requestError));
    } finally {
      setSaving(false);
    }
  };

  const setAttachments = (attachments: Attachment[]) =>
    setModule((current) => (current ? { ...current, attachments } : current));

  return (
    <div className="mt-6">
      <button
        className="inline-flex items-center gap-2 text-body-sm font-semibold text-brand-700 hover:text-brand-900"
        onClick={onBack}
      >
        <Icon name="arrow" className="size-4 rotate-180" />
        Все модули
      </button>
      <h3 className="mt-4 text-heading-md font-bold text-ink-950">
        {module ? "Редактирование модуля" : "Новый модуль"}
      </h3>

      <form className="mt-5 space-y-5" onSubmit={submit}>
        <label className={labelClass}>
          Название
          <input
            className={inputClass}
            maxLength={150}
            onChange={touch(setTitle)}
            placeholder="Например, Управление конфликтами"
            required
            value={title}
          />
        </label>
        <label className={labelClass}>
          Краткое описание
          <textarea
            className={`${inputClass} min-h-20`}
            maxLength={500}
            onChange={touch(setDescription)}
            value={description}
          />
        </label>

        <div>
          <div className="flex items-center justify-between gap-3">
            <label className={labelClass} htmlFor="module-content">
              Текст лекции (Markdown)
            </label>
            <button
              className={secondaryButton}
              onClick={() => setPreview((value) => !value)}
              type="button"
            >
              {preview ? "Редактировать" : "Предпросмотр"}
            </button>
          </div>
          {preview ? (
            <div className="mt-2 min-h-60 rounded-md border border-(--color-border) bg-white p-5">
              <Suspense fallback={<p className="text-body-sm text-ink-500">Загрузка…</p>}>
                {content.trim() ? (
                  <Markdown>{content}</Markdown>
                ) : (
                  <p className="text-body-sm text-ink-400">Текст пока пуст.</p>
                )}
              </Suspense>
            </div>
          ) : (
            <textarea
              className={`${inputClass} min-h-72 resize-y font-mono`}
              id="module-content"
              maxLength={100000}
              onChange={touch(setContent)}
              placeholder={"## Заголовок\n\nТекст лекции. Поддерживаются **жирный**, списки, [ссылки](https://example.com) и `код`."}
              value={content}
            />
          )}
        </div>

        <label className="flex items-center gap-3 text-body-sm font-semibold text-ink-700">
          <input
            checked={published}
            className="size-4 accent-brand-600"
            onChange={(event) => {
              setPublished(event.target.checked);
              setSaved(false);
            }}
            type="checkbox"
          />
          Опубликован (виден студентам)
        </label>

        {error && (
          <p className="text-body-sm text-red-600" role="alert">
            {error}
          </p>
        )}
        {saved && (
          <p className="text-body-sm text-success-600" role="status">
            Сохранено.
          </p>
        )}
        <button
          className="rounded-md bg-brand-600 px-5 py-2.5 text-body-sm font-bold text-white hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
          disabled={saving}
          type="submit"
        >
          {saving ? "Сохраняем…" : module ? "Сохранить" : "Создать модуль"}
        </button>
      </form>

      <MaterialsEditor
        attachments={module?.attachments ?? []}
        moduleId={module?.id ?? null}
        onChange={setAttachments}
      />
    </div>
  );
}

function MaterialsEditor({
  moduleId,
  attachments,
  onChange,
}: {
  moduleId: string | null;
  attachments: Attachment[];
  onChange: (attachments: Attachment[]) => void;
}) {
  const [title, setTitle] = useState("");
  const [linkUrl, setLinkUrl] = useState("");
  const [progress, setProgress] = useState<{ name: string; value: number } | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const videoInput = useRef<HTMLInputElement>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  if (!moduleId) {
    return (
      <section className="mt-8 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
        Сначала создайте модуль — после этого можно будет загрузить видео и файлы.
      </section>
    );
  }

  const upload = async (kind: "video" | "file", file: File | undefined) => {
    if (!file) return;
    const limit = kind === "video" ? MAX_VIDEO_BYTES : MAX_FILE_BYTES;
    if (file.size > limit) {
      setError(`Файл слишком большой (максимум ${formatSize(limit)}).`);
      return;
    }
    setBusy(true);
    setError("");
    setProgress({ name: file.name, value: 0 });
    try {
      const form = new FormData();
      // Порядок важен: сервер читает поток и должен узнать kind до файла.
      form.append("kind", kind);
      form.append("title", title);
      form.append("file", file);
      const created = await uploadFile<Attachment>(
        `/api/modules/${moduleId}/attachments`,
        form,
        (value) => setProgress({ name: file.name, value }),
      );
      onChange([...attachments, created]);
      setTitle("");
    } catch (requestError) {
      setError(errorText(requestError));
    } finally {
      setBusy(false);
      setProgress(null);
    }
  };

  const addLink = async () => {
    setBusy(true);
    setError("");
    try {
      const created = await api<Attachment>(`/api/modules/${moduleId}/links`, {
        method: "POST",
        body: { title, url: linkUrl },
      });
      onChange([...attachments, created]);
      setTitle("");
      setLinkUrl("");
    } catch (requestError) {
      setError(errorText(requestError));
    } finally {
      setBusy(false);
    }
  };

  const remove = async (attachment: Attachment) => {
    if (!window.confirm(`Удалить «${attachment.title}»?`)) return;
    setError("");
    try {
      await api(`/api/modules/${moduleId}/attachments/${attachment.id}`, { method: "DELETE" });
      onChange(attachments.filter((item) => item.id !== attachment.id));
    } catch (requestError) {
      setError(errorText(requestError));
    }
  };

  const videos = attachments.filter(isVideo);
  const files = attachments.filter((item) => !isVideo(item));

  return (
    <section className="mt-8 border-t border-(--color-border) pt-6" aria-labelledby="materials-title">
      <h4 className="text-heading-sm font-bold text-ink-900" id="materials-title">
        Видео и файлы
      </h4>
      <p className="mt-1 text-body-xs text-ink-500">
        Видео: файл до {formatSize(MAX_VIDEO_BYTES)} (mp4, webm, mov) или ссылка на YouTube / Vimeo.
        Файлы: до {formatSize(MAX_FILE_BYTES)} (pdf, презентации, документы, архивы).
      </p>

      <div className="mt-4 rounded-lg border border-(--color-border) p-4">
        <label className={labelClass}>
          Название (необязательно)
          <input
            className={inputClass}
            maxLength={150}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="Например, Запись лекции 1"
            value={title}
          />
        </label>
        <div className="mt-4 flex flex-wrap gap-3">
          <button
            className={secondaryButton}
            disabled={busy}
            onClick={() => videoInput.current?.click()}
            type="button"
          >
            Загрузить видео
          </button>
          <button
            className={secondaryButton}
            disabled={busy}
            onClick={() => fileInput.current?.click()}
            type="button"
          >
            Загрузить файл
          </button>
          <input
            accept={VIDEO_ACCEPT}
            className="hidden"
            onChange={(event) => {
              void upload("video", event.target.files?.[0]);
              event.target.value = "";
            }}
            ref={videoInput}
            type="file"
          />
          <input
            accept={FILE_ACCEPT}
            className="hidden"
            onChange={(event) => {
              void upload("file", event.target.files?.[0]);
              event.target.value = "";
            }}
            ref={fileInput}
            type="file"
          />
        </div>
        <div className="mt-4 flex flex-col gap-2 sm:flex-row">
          <input
            aria-label="Ссылка на видео"
            className="w-full rounded-md border border-(--color-border) px-3 py-2.5 text-body-sm outline-none focus:border-brand-500"
            onChange={(event) => setLinkUrl(event.target.value)}
            placeholder="https://www.youtube.com/watch?v=…"
            type="url"
            value={linkUrl}
          />
          <button
            className={`${secondaryButton} shrink-0`}
            disabled={busy || !linkUrl.trim()}
            onClick={() => void addLink()}
            type="button"
          >
            Добавить ссылку
          </button>
        </div>

        {progress && (
          <div className="mt-4" role="status">
            <div className="flex justify-between text-body-xs text-ink-600">
              <span className="truncate">Загружаем {progress.name}…</span>
              <span className="tabular-nums">{Math.round(progress.value * 100)}%</span>
            </div>
            <div className="mt-1 h-2 overflow-hidden rounded-full bg-ink-100">
              <div
                className="h-full rounded-full bg-brand-500 transition-all"
                style={{ width: `${progress.value * 100}%` }}
              />
            </div>
          </div>
        )}
        {error && (
          <p className="mt-4 text-body-sm text-red-600" role="alert">
            {error}
          </p>
        )}
      </div>

      <h5 className="mt-6 text-label font-bold uppercase text-ink-400">Видео ({videos.length})</h5>
      {videos.length === 0 ? (
        <p className="mt-2 text-body-xs text-ink-400">Видео пока нет.</p>
      ) : (
        <ul className="mt-3 grid gap-4 lg:grid-cols-2">
          {videos.map((video) => (
            <li className="rounded-lg border border-(--color-border) bg-white p-3" key={video.id}>
              <VideoPlayer attachment={video} />
              <div className="mt-3 flex items-center gap-3">
                <span className="min-w-0 flex-1 truncate text-body-sm font-semibold text-ink-800">
                  {video.title}
                </span>
                <span className="shrink-0 text-body-xs text-ink-500">
                  {video.kind === "video_link" ? "Ссылка" : formatSize(video.size)}
                </span>
                <button
                  aria-label={`Удалить ${video.title}`}
                  className="text-body-xs font-bold text-ink-400 hover:text-danger-600"
                  onClick={() => void remove(video)}
                >
                  ✕
                </button>
              </div>
            </li>
          ))}
        </ul>
      )}

      <h5 className="mt-6 text-label font-bold uppercase text-ink-400">Файлы ({files.length})</h5>
      {files.length === 0 ? (
        <p className="mt-2 text-body-xs text-ink-400">Файлов пока нет.</p>
      ) : (
        <ul className="mt-3 divide-y divide-(--color-border) rounded-lg border border-(--color-border) bg-white">
          {files.map((file) => (
            <li className="flex items-center gap-3 p-3" key={file.id}>
              <Icon name="board" className="size-4 shrink-0 text-ink-400" />
              <a
                className="min-w-0 flex-1 truncate text-body-sm font-semibold text-brand-700 hover:text-brand-900"
                href={mediaSrc(file)}
                rel="noreferrer"
                target="_blank"
              >
                {file.title}
              </a>
              <span className="shrink-0 text-body-xs text-ink-500">
                {file.name} · {formatSize(file.size)}
              </span>
              <button
                aria-label={`Удалить ${file.title}`}
                className="text-body-xs font-bold text-ink-400 hover:text-danger-600"
                onClick={() => void remove(file)}
              >
                ✕
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
