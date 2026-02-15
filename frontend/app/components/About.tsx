import { getAbout, type AboutData } from '@/lib/api'
import EmptyState from './EmptyState'

export default async function About() {
  let aboutData: AboutData | null = null

  try {
    aboutData = await getAbout()
  } catch (err) {
    console.error('Failed to fetch about data:', err)
  }

  if (!aboutData?.content?.trim()) {
    return <EmptyState title="No about section" />
  }

  return (
    <section className="mb-8">
      <p className="text-slate-300 leading-relaxed text-lg max-w-3xl">
        {aboutData.content}
      </p>
    </section>
  )
}
