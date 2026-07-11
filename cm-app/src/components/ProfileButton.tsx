import { useRef, useEffect } from "react";
import { LogOut, Settings } from "lucide-react";
import { useNavigate } from "react-router-dom";


export default function ProfileButton({
    open,
    setOpen
}:{
  open: any,
  setOpen: any
}) {
  const navigate = useNavigate();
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

  function logout(){
  window.dispatchEvent(
    new CustomEvent("app:logout",{

    })
  )
}

  function openSettings(){
    setOpen(false);
    navigate("/settings/users");
  }

  return (
    <div className="relative inline-block" ref={ref}>
      {/* Button */}
      <div 
        onClick={() => setOpen(!open)}
        className="h-8 w-8 rounded-full bg-purple-600 flex items-center justify-center text-white text-sm font-semibold cursor-pointer">
            C
      </div>
      {/* <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-1.5 px-3 py-1.5 rounded-md bg-black text-white text-sm"
      >
        Deploy
        <ChevronDown size={14} />
      </button> */}

      {/* Dropdown */}
      {open && (
        <div className="absolute right-0 mt-2 w-44 overflow-hidden bg-white rounded-md shadow-lg border z-50">
            <button
              onClick={openSettings}
              className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
            >
                <Settings size={16} />
                Settings
            </button>
            <button
              onClick={()=>{logout()}}
              className="w-full flex items-center gap-3 px-4 py-2 text-sm bg-black text-white hover:bg-gray-900"
            >
                <LogOut size={16} />
                Logout
            </button>
        </div>
      )}
    </div>
  );
}
