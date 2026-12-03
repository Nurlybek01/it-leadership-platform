export function UnreadBadge({ count }: { count: number }) {
  if (count < 1) return null;

  return (
    <span
      aria-label={`${count} непрочитанных сообщений`}
      className="inline-flex h-5 min-w-5 items-center justify-center gap-1 rounded-full bg-red-600 px-1.5 text-[10px] font-bold leading-none text-white"
      title={`${count} непрочитанных сообщений`}
    >
      <span aria-hidden="true" className="size-1.5 rounded-full bg-white" />
      {count}
    </span>
  );
}
