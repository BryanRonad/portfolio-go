import Experience from "@/app/components/Experience"
import { Suspense } from "react"

function Skeleton() {
  return (
    <div className="space-y-6 animate-pulse">
      {[1, 2, 3].map((i) => (
        <div key={i} className="relative pl-8 border-l border-slate-700 pb-6">
          <div className="h-5 bg-slate-800 rounded w-1/3 mb-2" />
          <div className="h-4 bg-slate-800 rounded w-1/4 mb-2" />
          <div className="h-4 bg-slate-800 rounded w-2/3" />
        </div>
      ))}
    </div>
  )
}

export default function ExperiencePage() {
  return (
    <Suspense fallback={<Skeleton />}>
      <Experience />
    </Suspense>
  )
}
