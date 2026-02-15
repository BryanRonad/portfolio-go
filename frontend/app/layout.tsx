import './globals.css'
import Navigation from './components/Navigation'
import { Work_Sans } from 'next/font/google'

const workSans = Work_Sans({ subsets: ['latin'] })

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body className={`${workSans.className} bg-slate-950 text-slate-100 min-h-screen flex flex-col`}>
        <Navigation />
        <main className="pt-32 flex-1 flex items-start justify-center px-8">
          <div className="w-full max-w-2xl">
            {children}
          </div>
        </main>
        <footer style={{ color: 'var(--footer)' }} className="px-8 py-3 text-xs text-center">
          &gt; built with coffee and claude
        </footer>
      </body>
    </html>
  )
}
