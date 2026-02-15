import Projects from "@/app/components/Projects"
import { Suspense } from "react"

function Skeleton() {
  return (
    <div className="grid gap-6 md:grid-cols-2 animate-pulse">
      {[1, 2, 3, 4].map((i) => (
        <div key={i} className="bg-slate-900 border border-slate-800 p-6 rounded-xl">
          <div className="h-5 bg-slate-800 rounded w-3/4 mb-2" />
          <div className="h-4 bg-slate-800 rounded w-full mb-4" />
          <div className="flex gap-2">
            <div className="h-6 bg-slate-800 rounded-full w-16" />
            <div className="h-6 bg-slate-800 rounded-full w-16" />
          </div>
        </div>
      ))}
    </div>
  )
}

export default function ProjectsPage() {
  return (
    <Suspense fallback={<Skeleton />}>
      <Projects />
    </Suspense>
  )
}
