import { useEffect, useState } from "react";
import type { MouseEvent } from "react";
import {
  countLabel,
  formatSize,
  isVideo,
  mediaSrc,
  type LectureModule,
  type ModuleSummary,
} from "../../../../entities/module/model/lecture";
import { VideoPlayer } from "../../../../entities/module/ui/VideoPlayer";
import { api } from "../../../../shared/api/client";
import { useApiData } from "../../../../shared/lib/useApiData";
import { navigate } from "../../../../shared/lib/router";
import { Icon } from "../../../../shared/ui/Icon";
import { Markdown } from "../../../../shared/ui/Markdown";

const cardClass =
  "rounded-xl border border-(--color-border) bg-white p-6 shadow-(--shadow-card) sm:p-8";

function followLink(event: MouseEvent<HTMLAnchorElement>, path: string) {
  if (
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey
  )
    return;
  event.preventDefault();
  navigate(path);
}

function BackLink() {
  return (
    <a
      className="inline-flex items-center gap-2 text-body-sm font-semibold text-brand-700 hover:text-brand-900"
      href="/dashboard/modules"
      onClick={(event) => followLink(event, "/dashboard/modules")}
    >
      <Icon name="arrow" className="size-4 rotate-180" />
      Все модули
    </a>
  );
}

function ModuleDetail({ id }: { id: string }) {
  const { data: module, error, loading } = useApiData<LectureModule>(
    `/api/modules/${id}`,
  );
  const [viewError, setViewError] = useState("");
  const [videoError, setVideoError] = useState("");

  useEffect(() => {
    if (!module) return;
    let active = true;
    api<void>(`/api/modules/${module.id}/view`, { method: "POST" }).catch(
      (requestError: unknown) => {
        if (active) {
          setViewError(
            requestError instanceof Error
              ? requestError.message
              : "Не удалось отметить просмотр лекции.",
          );
        }
      },
    );
    return () => {
      active = false;
    };
  }, [module]);

  if (loading) {
    return (
      <p className="text-body-sm text-ink-500" role="status">
        Загружаем лекцию…
      </p>
    );
  }
  if (error || !module) {
    return (
      <section className={cardClass} aria-labelledby="module-error-title">
        <h1
          className="font-display text-heading-xl font-bold text-ink-950"
          id="module-error-title"
        >
          Модуль не найден
        </h1>
        <p className="mt-2 text-body-sm text-ink-500">{error}</p>
        <div className="mt-4">
          <BackLink />
        </div>
      </section>
    );
  }

  const videos = module.attachments.filter(isVideo);
  const files = module.attachments.filter((item) => !isVideo(item));
  const recordVideoCompletion = (attachmentId: string) => {
    setVideoError("");
    void api<void>(
      `/api/modules/${module.id}/attachments/${attachmentId}/complete`,
      { method: "POST" },
    ).catch((requestError: unknown) => {
      setVideoError(
        requestError instanceof Error
          ? requestError.message
          : "Не удалось записать завершение видео.",
      );
    });
  };

  return (
    <div>
      <BackLink />
      {viewError && (
        <p className="mt-4 text-body-sm text-red-600" role="alert">
          Не удалось сохранить просмотр лекции: {viewError}
        </p>
      )}
      {videoError && (
        <p className="mt-4 text-body-sm text-red-600" role="alert">
          Не удалось сохранить просмотр видео: {videoError}
        </p>
      )}
      <header className="mb-6 mt-5">
        <p className="text-label font-bold uppercase tracking-wider text-brand-600">
          Лекция
        </p>
        <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950">
          {module.title}
        </h1>
        {module.description && (
          <p className="mt-2 max-w-3xl text-body-md text-ink-600">
            {module.description}
          </p>
        )}
      </header>

      {videos.length > 0 && (
        <section aria-labelledby="module-videos-title" className="mb-6 space-y-6">
          <h2 className="sr-only" id="module-videos-title">
            Видео
          </h2>
          {videos.map((video) => (
            <figure className={cardClass} key={video.id}>
              <VideoPlayer
                attachment={video}
                onEnded={() => recordVideoCompletion(video.id)}
              />
              <figcaption className="mt-3 text-body-sm font-semibold text-ink-800">
                {video.title}
              </figcaption>
            </figure>
          ))}
        </section>
      )}

      {module.content.trim() && (
        <div className={cardClass}>
          <Markdown>{module.content}</Markdown>
        </div>
      )}

      {files.length > 0 && (
        <section className={`mt-6 ${cardClass}`} aria-labelledby="module-files-title">
          <h2
            className="text-heading-sm font-bold text-ink-900"
            id="module-files-title"
          >
            Материалы
          </h2>
          <ul className="mt-3 space-y-2">
            {files.map((file) => (
              <li key={file.id}>
                <a
                  className="flex items-center gap-3 rounded-lg border border-(--color-border) px-3 py-2.5 transition hover:border-brand-300 hover:bg-brand-50/50"
                  href={mediaSrc(file)}
                  rel="noreferrer"
                  target="_blank"
                >
                  <Icon name="board" className="size-5 shrink-0 text-brand-600" />
                  <span className="min-w-0 flex-1 truncate text-body-sm font-semibold text-ink-800">
                    {file.title}
                  </span>
                  <span className="shrink-0 text-body-xs text-ink-500">
                    {file.name} · {formatSize(file.size)}
                  </span>
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}

      {videos.length === 0 && files.length === 0 && !module.content.trim() && (
        <p className="text-body-sm text-ink-500">
          Преподаватель пока не добавил материалы.
        </p>
      )}
    </div>
  );
}

function ModuleList() {
  const { data: modules, error, loading } =
    useApiData<ModuleSummary[]>("/api/modules");

  return (
    <section className={cardClass} aria-labelledby="student-modules-title">
      <p className="text-label font-bold uppercase tracking-wider text-brand-600">
        Обучение
      </p>
      <h1
        className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950"
        id="student-modules-title"
      >
        Лекции
      </h1>
      <p className="mt-2 max-w-2xl text-body-md text-ink-600">
        Лекционные материалы и видео от преподавателя.
      </p>

      {loading && (
        <p className="mt-8 text-body-sm text-ink-500" role="status">
          Загружаем модули…
        </p>
      )}
      {error && (
        <p className="mt-8 text-body-sm text-red-600" role="alert">
          Не удалось загрузить модули: {error}
        </p>
      )}
      {modules && modules.length === 0 && (
        <p className="mt-8 text-body-sm text-ink-500">
          Преподаватель пока не опубликовал ни одного модуля.
        </p>
      )}

      <ol className="mt-8 grid gap-4 xl:grid-cols-2">
        {modules?.map((module, index) => {
          const modulePath = `/dashboard/modules/${module.id}`;
          return (
            <li className="list-none" key={module.id}>
              <a
                className="block h-full min-h-44 rounded-xl border border-(--color-border) bg-white p-5 transition hover:-translate-y-0.5 hover:border-brand-300 hover:shadow-(--shadow-card-hover) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-600"
                href={modulePath}
                onClick={(event) => followLink(event, modulePath)}
              >
                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-50 text-body-sm font-bold text-brand-700">
                  {index + 1}
                </span>
                <h2 className="mt-4 text-heading-md font-bold text-ink-950">
                  {module.title}
                </h2>
                {module.description && (
                  <p className="mt-2 text-body-sm text-ink-600">
                    {module.description}
                  </p>
                )}
                <p className="mt-5 flex flex-wrap gap-x-4 gap-y-1 text-body-xs font-semibold text-brand-700">
                  <span>Открыть лекцию</span>
                  {module.videoCount > 0 && (
                    <span className="text-ink-500">
                      {countLabel(module.videoCount, ["видео", "видео", "видео"])}
                    </span>
                  )}
                  {module.fileCount > 0 && (
                    <span className="text-ink-500">
                      {countLabel(module.fileCount, ["файл", "файла", "файлов"])}
                    </span>
                  )}
                </p>
              </a>
            </li>
          );
        })}
      </ol>
    </section>
  );
}

export function ModulesPage({ path }: { path: string }) {
  const moduleId = path.match(/^\/dashboard\/modules\/([^/]+)\/?$/)?.[1];
  return moduleId ? <ModuleDetail id={moduleId} key={moduleId} /> : <ModuleList />;
}
