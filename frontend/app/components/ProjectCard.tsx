'use client'

import { useState } from 'react'
import type { Project, ProjectMedia } from '@/lib/api'

function extractYouTubeId(url?: string, video_id?: string): string | null {
  if (video_id) return video_id
  if (!url) return null
  const patterns = [
    /youtube\.com\/watch\?v=([a-zA-Z0-9_-]+)/,
    /youtu\.be\/([a-zA-Z0-9_-]+)/,
    /youtube\.com\/embed\/([a-zA-Z0-9_-]+)/,
  ]
  for (const pattern of patterns) {
    const match = url.match(pattern)
    if (match) return match[1]
  }
  return null
}

function YouTubeEmbed({ videoId, caption }: { videoId: string; caption?: string }) {
  return (
    <div className="relative w-full bg-slate-800 aspect-video overflow-hidden rounded">
      <iframe
        width="100%"
        height="100%"
        src={`https://www.youtube.com/embed/${videoId}`}
        title={caption || 'YouTube video'}
        className="w-full h-full"
        allowFullScreen
        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
      />
    </div>
  )
}

function MediaDisplay({
  media,
  isYouTube,
  isVideo,
}: {
  media: ProjectMedia
  isYouTube: boolean
  isVideo: boolean
}) {
  if (isYouTube) {
    return <YouTubeEmbed videoId={extractYouTubeId(media.url, media.video_id)!} caption={media.caption} />
  }
  if (media.type === 'image' && media.url) {
    return (
      <img
        src={media.url}
        alt={media.caption || 'Project preview'}
        className="w-full h-full object-cover group-hover:opacity-90 transition-opacity"
      />
    )
  }
  if (isVideo && media.url) {
    return <video src={media.url} className="w-full h-full object-cover group-hover:opacity-90 transition-opacity" preload="none" />
  }
  return null
}

function NavigationArrows({ onPrev, onNext }: { onPrev: () => void; onNext: () => void }) {
  return (
    <>
      <button
        onClick={(e) => {
          e.stopPropagation()
          onPrev()
        }}
        className="absolute left-2 top-1/2 -translate-y-1/2 bg-black/50 hover:bg-black/70 text-white p-2 rounded md:opacity-0 md:group-hover:opacity-100 transition-opacity"
      >
        ←
      </button>
      <button
        onClick={(e) => {
          e.stopPropagation()
          onNext()
        }}
        className="absolute right-2 top-1/2 -translate-y-1/2 bg-black/50 hover:bg-black/70 text-white p-2 rounded md:opacity-0 md:group-hover:opacity-100 transition-opacity"
      >
        →
      </button>
    </>
  )
}

function ModalNavigationArrows({ onPrev, onNext }: { onPrev: () => void; onNext: () => void }) {
  return (
    <>
      <button
        onClick={(e) => {
          e.stopPropagation()
          onPrev()
        }}
        className="absolute left-4 top-1/2 -translate-y-1/2 bg-black/50 hover:bg-black/70 text-white px-3 py-2 rounded text-lg"
      >
        ←
      </button>
      <button
        onClick={(e) => {
          e.stopPropagation()
          onNext()
        }}
        className="absolute right-4 top-1/2 -translate-y-1/2 bg-black/50 hover:bg-black/70 text-white px-3 py-2 rounded text-lg"
      >
        →
      </button>
    </>
  )
}

export default function ProjectCard({ project }: { project: Project }) {
  const [showModal, setShowModal] = useState(false)
  const [currentMediaIndex, setCurrentMediaIndex] = useState(0)

  const media = project.media || []
  const hasMedia = media.length > 0
  const currentMedia = media[currentMediaIndex] || null
  const currentYouTubeId = currentMedia ? extractYouTubeId(currentMedia.url, currentMedia.video_id) : null

  const nextMedia = () => setCurrentMediaIndex((prev) => (prev + 1) % media.length)
  const prevMedia = () => setCurrentMediaIndex((prev) => (prev - 1 + media.length) % media.length)

  return (
    <>
      <div
        onClick={() => hasMedia && setShowModal(true)}
        className={`bg-slate-900 border border-slate-800 rounded-xl overflow-hidden transition-all group ${hasMedia ? 'cursor-pointer hover:border-slate-700' : ''}`}
      >
        <div className="p-6 relative">
          {hasMedia && (
            <div className="hidden md:block absolute top-2 right-2 bg-amber-400 text-slate-900 px-2 py-1 rounded text-xs font-medium opacity-0 group-hover:opacity-100 transition-opacity">
              Click to expand
            </div>
          )}
          <h3 className="text-lg font-semibold text-slate-100 mb-2">{project.title}</h3>
          <p className="text-slate-400 mb-4 text-sm leading-relaxed">{project.description}</p>
          <div className="flex flex-wrap gap-2">
            {(project.tags || []).map((tag) => (
              <span key={tag} className="px-3 py-1 text-xs bg-slate-800 text-amber-400 rounded-full border border-slate-700">
                {tag}
              </span>
            ))}
          </div>
        </div>
      </div>

      {showModal && hasMedia && (
        <div
          className="fixed inset-0 bg-black/80 z-50 flex items-center justify-center p-4"
          onClick={() => setShowModal(false)}
        >
          <div
            className="w-full max-w-4xl max-h-[90vh] bg-slate-900 rounded-xl overflow-hidden flex flex-col"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex justify-between items-center p-6 border-b border-slate-800">
              <h2 className="text-2xl font-bold text-slate-100">{project.title}</h2>
              <button
                onClick={() => setShowModal(false)}
                className="text-slate-400 hover:text-slate-100 text-2xl"
              >
                ✕
              </button>
            </div>

            <div className="flex-1 overflow-y-auto">
              <div className="px-6 pt-6">
                <div className="relative w-full bg-slate-800 aspect-video overflow-hidden rounded group">
                  {currentMedia && (
                    <MediaDisplay
                      media={currentMedia}
                      isYouTube={currentYouTubeId !== null}
                      isVideo={currentMedia.type === 'video'}
                    />
                  )}

                  {media.length > 1 && <ModalNavigationArrows onPrev={prevMedia} onNext={nextMedia} />}
                  <div className="absolute bottom-4 right-4 bg-black/60 px-3 py-2 rounded text-white">
                    {currentMediaIndex + 1} / {media.length}
                  </div>
                </div>
              </div>

              {currentMedia?.caption && (
                <p className="text-center text-xs text-slate-400 mt-2">{currentMedia.caption}</p>
              )}

              <div className="p-6">
                <h3 className="text-xl font-semibold text-slate-100 mb-4">About</h3>
                <p className="text-slate-300 mb-6 leading-relaxed">{project.description}</p>

                {project.tags && project.tags.length > 0 && (
                  <>
                    <h3 className="text-xl font-semibold text-slate-100 mb-3">Technologies</h3>
                    <div className="flex flex-wrap gap-2">
                      {project.tags.map((tag) => (
                        <span key={tag} className="px-3 py-2 text-sm bg-slate-800 text-amber-400 rounded-full border border-slate-700">
                          {tag}
                        </span>
                      ))}
                    </div>
                  </>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  )
}
