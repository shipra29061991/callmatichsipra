import { GitBranch, Github, Key, Plus } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../auth/AuthProvider";
import { PUBLIC_API_BASE } from "../lib/constants";


export default function ProviderAddButton(){

    const dropdownRef = useRef<HTMLDivElement>(null);
    const [dropdownOpen, setDropdownOpen] = useState(false);
    const navigate = useNavigate();
    const {token} = useAuth()

    useEffect(() => {
        const handler = (e: any) => {
          if (dropdownRef.current && !dropdownRef.current.contains(e.target)) {
            setDropdownOpen(false);
          }
        };
        document.addEventListener("mousedown", handler);
        return () => document.removeEventListener("mousedown", handler);
      }, []);
    
      const handleAddProvider = (providerType: string) => {
        setDropdownOpen(false);
        const fromurl = encodeURIComponent(window.location.href);
        switch (providerType) {
          case "ssh":
            navigate("/private-key/");
            break;
          case "github":
            window.location.href = `${PUBLIC_API_BASE}/github/redirect?token=${token}&fromurl=${fromurl}`;
            break;
          case "gitlab":
            window.location.href = `${PUBLIC_API_BASE}/gitlab/redirect?token=${token}&fromurl=${fromurl}`;
            break;
          case "bitbucket":
            window.location.href = `${PUBLIC_API_BASE}/bitbucket/redirect?token=${token}&fromurl=${fromurl}`;
            break;
        }
      };


    return (

        <div className="relative inline-block" ref={dropdownRef}>
          {/* Button */}
          <button
            onClick={() => setDropdownOpen(!dropdownOpen)}
            className="flex items-center gap-2 bg-gray-900 text-white px-4 py-2 rounded-md hover:bg-gray-800 transition"
          >
            <Plus size={16} />
            Add Provider
          </button>

          {/* Dropdown */}
          {dropdownOpen && (
            <div className="absolute right-0 mt-2 w-56 bg-white rounded-md shadow-lg border z-50">
              <button
                onClick={() => handleAddProvider("ssh")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <Key size={16} />
                SSH Key
              </button>
              <button
                onClick={() => handleAddProvider("github")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <Github size={16} />
                GitHub
              </button>
              <button
                onClick={() => handleAddProvider("gitlab")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <GitBranch size={16} />
                GitLab
              </button>
              <button
                onClick={() => handleAddProvider("bitbucket")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <GitBranch size={16} />
                Bitbucket
              </button>
            </div>
          )}
        </div>
    )

}