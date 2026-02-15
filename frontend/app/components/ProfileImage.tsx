export default function ProfileImage() {
  return (
    <section className="flex justify-center mb-8">
      <div className="w-48 h-48 rounded-2xl overflow-hidden border border-slate-700 shadow-2xl">
        <img
          src="https://via.placeholder.com/192"
          alt="Profile"
          className="w-full h-full object-cover"
        />
      </div>
    </section>
  )
}
