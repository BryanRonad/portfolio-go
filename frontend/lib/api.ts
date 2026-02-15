const API_URL = process.env.NEXT_PUBLIC_API_INTERNAL_URL || 'http://localhost:3000'

async function fetchAPI<T>(endpoint: string): Promise<T> {
  const url = `${API_URL}/api${endpoint}`
  const response = await fetch(url, {
    method: 'GET',
    headers: { 'Content-Type': 'application/json' },
    next: process.env.NODE_ENV === 'production' ? { revalidate: 3600 } : { revalidate: 0 },
  })

  if (!response.ok) {
    throw new Error(`Failed to fetch ${endpoint}: ${response.status}`)
  }

  return response.json() as Promise<T>
}

export interface AboutData {
  id?: string
  content?: string
  created_at?: string
  updated_at?: string
}

export interface Experience {
  id: string
  title: string
  company: string
  period: string
  description: string
  descriptions: string[]
  start_date?: string
  end_date?: string
  created_at?: string
  updated_at?: string
}

export interface ProjectMedia {
  type: 'image' | 'video'
  url: string
  caption?: string
  video_id?: string // YouTube video ID (e.g., "dQw4w9WgXcQ")
}

export interface Project {
  id: string
  title: string
  description: string
  technologies?: string
  tags?: string[]
  media?: ProjectMedia[]
  created_at?: string
  updated_at?: string
}

export async function getAbout(): Promise<AboutData> {
  return fetchAPI<AboutData>('/portfolio/about')
}

export async function getExperiences(): Promise<Experience[]> {
  return fetchAPI<Experience[]>('/portfolio/experience')
}

export async function getProjects(): Promise<Project[]> {
  return fetchAPI<Project[]>('/portfolio/projects')
}
