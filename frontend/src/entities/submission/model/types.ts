export type SubmissionStatus = 'submitted' | 'accepted' | 'returned'

export type Submission = {
  id: string
  taskId: string
  taskTitle: string
  taskWeek: number
  teamId: string
  teamName: string
  submittedBy: string
  url: string
  comment: string
  status: SubmissionStatus
  reviewComment: string
  reviewedAt: string | null
  updatedAt: string
}

export const submissionLabels: Record<SubmissionStatus | 'none', string> = {
  none: 'Не сдано',
  submitted: 'На проверке',
  accepted: 'Принято',
  returned: 'На доработку',
}

export const submissionStyles: Record<SubmissionStatus | 'none', string> = {
  none: 'bg-ink-100 text-ink-600',
  submitted: 'bg-brand-50 text-brand-700',
  accepted: 'bg-success-50 text-success-600',
  returned: 'bg-warning-50 text-warning-600',
}
