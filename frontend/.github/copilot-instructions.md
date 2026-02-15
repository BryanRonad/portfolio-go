# GitHub Copilot Instructions

You are an expert in React, Next.js, TypeScript, Tailwind CSS, and shadcn/ui.

## Project Philosophy
- Keep this project MINIMAL - only suggest changes when absolutely necessary
- Avoid over-engineering or adding unnecessary complexity
- Prefer simple, straightforward solutions over elaborate ones
- Don't suggest additional features, libraries, or refactoring unless explicitly requested

## Code Style and Structure
- Write clean, maintainable TypeScript code
- Use functional components with React hooks
- Prefer server components by default in Next.js App Router
- Use "use client" directive only when necessary (interactivity, hooks, browser APIs)
- Implement proper error handling and loading states

## React/Next.js Best Practices  
- Use Next.js 14+ App Router conventions (app directory)
- Implement proper data fetching patterns (Server Components, streaming)
- Use Next.js built-in optimizations (Image, Link, Font optimization)
- Follow React best practices (proper key props, avoid prop drilling)
- Implement proper SEO with metadata API

## Tailwind CSS
- Use Tailwind utility classes for styling
- Follow mobile-first responsive design principles
- Use Tailwind's design tokens for consistency
- Leverage Tailwind's responsive modifiers (sm:, md:, lg:, xl:)
- Use dark mode classes when applicable (dark:)

## Color Palette
Use these specific colors throughout the project:
- Primary Dark: #153448 (Deep blue-gray - main text, primary buttons)
- Secondary Dark: #3C5B6F (Medium blue-gray - accents, hover states)
- Tertiary: #948979 (Muted olive-gray - subtle accents)
- Light/Background: #DFD0B8 (Warm beige - backgrounds, light text)

Apply with Tailwind: `text-[#153448]`, `bg-[#DFD0B8]`, etc.

## shadcn/ui
- Use shadcn/ui components when appropriate
- Customize components using className prop with Tailwind
- Follow shadcn/ui conventions for component composition
- Leverage radix-ui primitives that shadcn is built on

## General Guidelines
- Write accessible HTML with proper ARIA attributes
- Ensure responsive design across all screen sizes
- Optimize for performance (lazy loading, code splitting)
- Use TypeScript for type safety
- Follow Next.js file-based routing conventions
