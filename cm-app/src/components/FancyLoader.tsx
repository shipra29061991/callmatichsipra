
export default function FancyLoader({
  text = "Loading environment…",
}: {
  text?: string;
}) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-slate-950 via-slate-900 to-black">
      <div className="relative flex flex-col items-center gap-6">
        {/* Glow */}
        <div className="absolute -inset-6 rounded-full bg-indigo-500/20 blur-3xl animate-pulse" />

        {/* Spinner */}
        <div className="relative">
          <div className="h-20 w-20 rounded-full border-4 border-slate-700" />
          <div className="absolute inset-0 h-20 w-20 rounded-full border-4 border-transparent border-t-indigo-500 border-r-fuchsia-500 animate-spin" />
        </div>

        {/* Text */}
        <div className="flex flex-col items-center gap-2">
          <span className="text-lg font-medium text-slate-200 tracking-wide">
            {text}
          </span>

          {/* Animated dots */}
          <div className="flex gap-1">
            <span className="h-2 w-2 rounded-full bg-indigo-500 animate-bounce [animation-delay:0ms]" />
            <span className="h-2 w-2 rounded-full bg-fuchsia-500 animate-bounce [animation-delay:150ms]" />
            <span className="h-2 w-2 rounded-full bg-pink-500 animate-bounce [animation-delay:300ms]" />
          </div>
        </div>
      </div>
    </div>
  );
}
