import { ChevronDown, Loader2 } from "lucide-react";
import { useRef, useEffect } from "react";


export default function DeployButton({
    deployLatestCommit,
    deploySpecificCommit,
    restartService,
    open,
    setOpen, 
    loading
}:{
  deployLatestCommit: any,
  deploySpecificCommit: any,
  restartService: any,
  open: any,
  setOpen: any,
  loading: any,
}) {
  
  const ref = useRef<HTMLDivElement>(null);

  // Close on outside click
  useEffect(() => {
    const handler = (e: any) => {
      if (ref.current && !ref.current?.contains(e.target)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  if(loading){
    return (
      <div className="relative inline-block">
        <button
          onClick={() => setOpen(!open)}
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-black text-white text-sm"
        >
          <Loader2 size={14} className="animate-spin" />
      </button>  
      </div>
    )
  }

  return (
    <div className="relative inline-block" ref={ref}>
      {/* Button */}
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-black text-white text-sm"
      >
        Deploy
        <ChevronDown size={14} />
      </button>

      {/* Dropdown */}
      {open && (
        <div className="absolute right-0 mt-2 w-64 bg-white rounded-md shadow-lg border z-50">
            <button onClick={()=>{deployLatestCommit()}} className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                Deploy Latest Commit
            </button>
            <button onClick={deploySpecificCommit} className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                Deploy Specific Commit
            </button>
            <button onClick={restartService} className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100">
                Restart Service
            </button>
        </div>
      )}
    </div>
  );
}
