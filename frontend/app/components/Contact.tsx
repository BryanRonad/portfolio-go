export default function Contact() {
  return (
    <section>
      <h2 className="text-3xl font-bold text-slate-100 mb-8">Get in Touch</h2>
      <div className="space-y-4">
        <div>
          <h3 className="font-semibold text-amber-400 mb-2 text-sm uppercase tracking-wide">Email</h3>
          <a href="mailto:your.email@example.com" className="text-slate-300 hover:text-amber-400 transition-colors">
            your.email@example.com
          </a>
        </div>
        <div>
          <h3 className="font-semibold text-amber-400 mb-2 text-sm uppercase tracking-wide">LinkedIn</h3>
          <a href="https://linkedin.com" target="_blank" rel="noopener noreferrer" className="text-slate-300 hover:text-amber-400 transition-colors">
            linkedin.com/in/yourprofile
          </a>
        </div>
        <div>
          <h3 className="font-semibold text-amber-400 mb-2 text-sm uppercase tracking-wide">GitHub</h3>
          <a href="https://github.com" target="_blank" rel="noopener noreferrer" className="text-slate-300 hover:text-amber-400 transition-colors">
            github.com/yourprofile
          </a>
        </div>
      </div>
    </section>
  )
}
