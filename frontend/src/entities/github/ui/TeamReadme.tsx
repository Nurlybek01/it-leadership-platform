import { useEffect, useState } from "react";
import ReactMarkdown from "react-markdown";
import type { Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { api } from "../../../shared/api/client";
import type { TeamReadme as TeamReadmeData } from "../model/types";

// Сырой HTML react-markdown не выполняет; стили задаём сами (плагина typography нет).
const markdownComponents: Components = {
  h1: (p) => (
    <h1
      className="mt-4 mb-2 border-b border-(--color-border) pb-1 text-heading-md font-bold text-ink-900 first:mt-0"
      {...p}
    />
  ),
  h2: (p) => (
    <h2
      className="mt-4 mb-2 border-b border-(--color-border) pb-1 text-body-md font-bold text-ink-900 first:mt-0"
      {...p}
    />
  ),
  h3: (p) => (
    <h3
      className="mt-3 mb-1 text-body-sm font-bold text-ink-900 first:mt-0"
      {...p}
    />
  ),
  h4: (p) => (
    <h4
      className="mt-3 mb-1 text-body-sm font-semibold text-ink-900 first:mt-0"
      {...p}
    />
  ),
  p: (p) => <p className="my-2" {...p} />,
  a: ({ href, ...p }) => (
    <a
      className="font-semibold text-brand-700 underline"
      href={href}
      rel="noreferrer noopener"
      target="_blank"
      {...p}
    />
  ),
  ul: (p) => <ul className="my-2 list-disc pl-5" {...p} />,
  ol: (p) => <ol className="my-2 list-decimal pl-5" {...p} />,
  blockquote: (p) => (
    <blockquote
      className="my-2 border-l-4 border-ink-200 pl-3 text-ink-600"
      {...p}
    />
  ),
  hr: () => <hr className="my-3 border-(--color-border)" />,
  pre: (p) => (
    <pre
      className="my-2 overflow-auto rounded-md bg-ink-50 p-2.5 font-mono text-[11px]"
      {...p}
    />
  ),
  code: ({ className, ...p }) => (
    <code
      className={`${className ?? ""} rounded bg-ink-50 px-1 font-mono text-[11px]`}
      {...p}
    />
  ),
  table: (p) => (
    <div className="my-2 overflow-auto">
      <table className="border-collapse text-body-xs" {...p} />
    </div>
  ),
  th: (p) => (
    <th
      className="border border-(--color-border) bg-ink-50 px-2 py-1 text-left font-semibold"
      {...p}
    />
  ),
  td: (p) => <td className="border border-(--color-border) px-2 py-1" {...p} />,
  // Относительные пути картинок README на нашем сайте не работают — показываем подпись.
  img: ({ src, alt }) =>
    typeof src === "string" && /^https:\/\//.test(src) ? (
      <img
        alt={alt ?? ""}
        className="my-2 max-w-full"
        loading="lazy"
        src={src}
      />
    ) : (
      <span className="text-ink-500">[{alt || "изображение"}]</span>
    ),
};

/** README из корня репозитория команды, отрисовывается как Markdown. */
export function TeamReadme({ path, embedded = false }: { path: string; embedded?: boolean }) {
  const [readme, setReadme] = useState<TeamReadmeData | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api<TeamReadmeData>(path)
      .then((data) => {
        if (active) setReadme(data);
      })
      .catch((requestError: unknown) => {
        if (active) {
          const reason =
            requestError instanceof Error
              ? requestError.message
              : "неизвестная ошибка";
          setError(`Не удалось загрузить README: ${reason}`);
        }
      });
    return () => {
      active = false;
    };
  }, [path]);

  return (
    <div className={embedded ? "" : "mt-4 border-t border-(--color-border) pt-3"}>
      {!embedded && (
        <p className="text-label font-bold uppercase text-ink-500">
          {readme?.name ?? "README"}
        </p>
      )}
      {error ? (
        <p className="mt-2 text-body-xs text-red-700" role="alert">
          {error}
        </p>
      ) : !readme ? (
        <p className="mt-2 text-body-xs text-ink-500">Загружаем README…</p>
      ) : !readme.exists ? (
        <p className="mt-2 rounded-lg bg-amber-50 p-2.5 text-body-xs text-amber-800">
          {readme.hasRepo
            ? "README нет: в корне репозитория нет файла README."
            : "README нет: репозиторий ещё не создан."}
        </p>
      ) : (
        <>
          <div className="mt-2 max-h-96 overflow-auto rounded-lg bg-white p-3 text-body-xs wrap-break-word text-ink-800">
            <ReactMarkdown
              components={markdownComponents}
              remarkPlugins={[remarkGfm]}
            >
              {readme.content ?? ""}
            </ReactMarkdown>
          </div>
          {readme.truncated && (
            <p className="mt-1 text-body-xs text-ink-500">
              README длинный, показано только начало.
            </p>
          )}
        </>
      )}
    </div>
  );
}
