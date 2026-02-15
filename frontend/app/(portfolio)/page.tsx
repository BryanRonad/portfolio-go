import Hero from "@/app/components/Hero"
import ProfileImage from "@/app/components/ProfileImage"
import About from "@/app/components/About"
import { Suspense } from "react"

function Skeleton() {
  return (
    <div className="animate-pulse space-y-3">
      <div className="h-8 bg-slate-800 rounded w-1/4" />
      <div className="h-4 bg-slate-800 rounded w-3/4" />
      <div className="h-4 bg-slate-800 rounded w-2/3" />
    </div>
  )
}

export default function Page() {
  return (
    <div className="space-y-12">
      <Hero />
      <ProfileImage />
      <Suspense fallback={<Skeleton />}>
        <About />
      </Suspense>
    </div>
  )
}
