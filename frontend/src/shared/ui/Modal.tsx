export function Modal({
  title,
  children,
  onClose,
  size = "md",
}: {
  title: string;
  children: React.ReactNode;
  onClose: () => void;
  size?: "md" | "lg";
}) {
  return (
    <div
      className="fixed inset-0 z-10 flex items-center justify-center bg-ink-950/40 p-5"
      role="presentation"
      onMouseDown={onClose}
    >
      <div
        className={`max-h-[90vh] w-full overflow-y-auto rounded-xl bg-white p-6 shadow-(--shadow-popover) sm:p-8 ${size === "lg" ? "max-w-3xl" : "max-w-lg"}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby="modal-title"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className="flex items-start justify-between gap-4">
          <h2
            className="text-heading-lg font-bold text-ink-950"
            id="modal-title"
          >
            {title}
          </h2>
          <button
            className="text-body-sm font-bold text-ink-400 hover:text-ink-800"
            aria-label="Закрыть"
            onClick={onClose}
          >
            Закрыть
          </button>
        </div>
        {children}
      </div>
    </div>
  );
}
