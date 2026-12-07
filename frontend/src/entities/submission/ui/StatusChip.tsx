import { submissionLabels, submissionStyles, type SubmissionStatus } from '../model/types'

export function StatusChip({ status }: { status?: SubmissionStatus }) {
  const key = status ?? 'none'
  return (
    <span className={`shrink-0 rounded-full px-2.5 py-1 text-[11px] font-bold ${submissionStyles[key]}`}>
      {submissionLabels[key]}
    </span>
  )
}
