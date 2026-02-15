import { getProjects, type Project } from '@/lib/api'
import EmptyState from './EmptyState'
import ProjectCard from './ProjectCard'

export default async function ProjectsSection() {
  let projects: Project[] = []

  try {
    const data = await getProjects()
    projects = Array.isArray(data) ? data : []
  } catch (err) {
    console.error('Failed to fetch projects data:', err)
  }

  if (!projects.length) {
    return <EmptyState title="No projects yet" />
  }

  return (
    <section>
      <h2 className="text-3xl font-bold text-slate-100 mb-10">Projects</h2>
      <div className="grid gap-6 md:grid-cols-2">
        {projects.map((project) => (
          <ProjectCard key={project.id} project={project} />
        ))}
      </div>
    </section>
  )
}
