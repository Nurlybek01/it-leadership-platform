import ReactMarkdown from 'react-markdown'

export function Markdown({ children }: { children: string }) {
  return (
    <div className="prose-module">
      <ReactMarkdown
        components={{
          h1: ({ children }) => <h2 className="mb-3 mt-8 font-display text-heading-lg font-bold text-ink-950 first:mt-0">{children}</h2>,
          h2: ({ children }) => <h2 className="mb-3 mt-8 font-display text-heading-md font-bold text-ink-950 first:mt-0">{children}</h2>,
          h3: ({ children }) => <h3 className="mb-2 mt-6 text-heading-sm font-bold text-ink-900">{children}</h3>,
          p: ({ children }) => <p className="mb-4 text-body-md leading-7 text-ink-700">{children}</p>,
          ul: ({ children }) => <ul className="mb-5 list-disc space-y-2 pl-6 text-body-md leading-7 text-ink-700">{children}</ul>,
          ol: ({ children }) => <ol className="mb-5 list-decimal space-y-2 pl-6 text-body-md leading-7 text-ink-700">{children}</ol>,
          li: ({ children }) => <li className="pl-1">{children}</li>,
          a: ({ children, href }) => (
            <a className="font-semibold text-brand-700 underline decoration-brand-300 underline-offset-2 hover:text-brand-900" href={href} rel="noreferrer" target="_blank">
              {children}
            </a>
          ),
          blockquote: ({ children }) => <blockquote className="mb-5 border-l-4 border-brand-300 pl-4 text-ink-600">{children}</blockquote>,
          code: ({ children }) => <code className="rounded bg-ink-100 px-1.5 py-0.5 font-mono text-body-sm text-ink-800">{children}</code>,
        }}
      >
        {children}
      </ReactMarkdown>
    </div>
  )
}
