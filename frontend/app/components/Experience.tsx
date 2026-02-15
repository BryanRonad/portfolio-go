import { getExperiences, type Experience } from '@/lib/api'
import EmptyState from './EmptyState'

function formatDateRange(startDate: string, endDate?: string): string {
  const start = new Date(startDate)
  const startMonth = start.toLocaleString('default', { month: 'short', year: 'numeric' })
  
  if (!endDate) {
    return `${startMonth} - Present`
  }
  
  const end = new Date(endDate)
  const endMonth = end.toLocaleString('default', { month: 'short', year: 'numeric' })
  
  return `${startMonth} - ${endMonth}`
}

export default async function ExperienceSection() {
  let experiences: Experience[] = []

  try {
    const data = await getExperiences()
    experiences = Array.isArray(data) ? data : []
  } catch (err) {
    console.error('Failed to fetch experience data:', err)
  }

  if (!experiences.length) {
    return <EmptyState title="No experience entries" />
  }

  return (
    <section>
      <h2 className="text-3xl font-bold text-slate-100 mb-10">Experience</h2>
      <div className="space-y-6">
        {experiences.map((exp) => {
          const dateRange = exp.start_date ? formatDateRange(exp.start_date, exp.end_date) : exp.period
          const descriptions = exp.descriptions?.length ? exp.descriptions : exp.description ? [exp.description] : []

          return (
            <div key={exp.id} className="relative pl-8 border-l border-slate-700 pb-6">
              <h3 className="text-xl font-semibold text-slate-100 mb-1">{exp.title}</h3>
              <p className="text-amber-400 font-medium">{exp.company}</p>
              <p className="text-xs text-slate-500 mb-3">{dateRange}</p>
              {descriptions.length > 0 && (
                <ul className="text-slate-300 space-y-1">
                  {descriptions.map((desc, idx) => (
                    <li key={idx} className="flex gap-2">
                      <span className="text-amber-400 mt-0.5">•</span>
                      <span>{desc}</span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}
