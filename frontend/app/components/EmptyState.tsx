interface EmptyStateProps {
  title?: string
}

export default function EmptyState({ title = "No content yet" }: EmptyStateProps) {
  return (
    <div className="flex items-center justify-center py-12 px-4">
      <div className="text-center">
        <p className="text-2xl font-bold text-slate-600 mb-4">zip. zilch. nada.</p>
        <p className="text-slate-400 text-sm">{title}</p>
      </div>
    </div>
  )
}
