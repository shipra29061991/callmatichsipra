import { Search, HelpCircle, ShieldCheck, Terminal } from "lucide-react";
import ProfileButton from "./ProfileButton";
import { useState } from "react";
import { NavLink } from "react-router-dom";

export default function HeaderMenu() {
  
  
  const [profileOpen, setProfileOpen] = useState(false)

  return (
    <header className="w-full border-b bg-white">
      <div className="flex items-center justify-between px-4 py-2">
        {/* Left */}
        <div className="flex items-center gap-4">
          <NavLink to="/">
            <div className="flex items-center gap-2 cursor-pointer">
              <div className="w-12 h-12 bg-indigo-600 rounded-2xl flex items-center justify-center shadow-xl shadow-indigo-200 hover:rotate-0 transition-transform duration-300">
                <Terminal className="w-4 h-4 text-white" strokeWidth={2.5} />
                {/* <ShieldCheck className="text-white" size={28} /> */}
              </div>
              
            </div>

          </NavLink>
          
        </div>

        {/* Center */}
        {/* <div className="hidden md:flex items-center gap-2 text-gray-700 font-medium">
          <span className="text-sm">Projects</span>
        </div> */}

        {/* Right */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2 px-3 py-1.5 rounded-md border text-sm text-gray-600">
            <Search size={14} />
            <span>Search</span>
            <span className="ml-1 text-xs text-gray-400">⌘ K</span>
          </div>

          {/* <AddNewDropdown align="right" /> */}

          <button className="p-2 rounded-md hover:bg-gray-100">
            <HelpCircle size={18} className="text-gray-600" />
          </button>

          <ProfileButton
            open={profileOpen}
            setOpen={setProfileOpen}
          ></ProfileButton>
        </div>
      </div>
    </header>
  );
}
