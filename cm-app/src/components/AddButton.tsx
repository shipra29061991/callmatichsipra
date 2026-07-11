import { useEffect, useRef, useState } from "react";
import {
  Plus,
  Globe,
  Lock,
  Server,
  Clock,
  Database,
  Layers,
  Folder,
  Layout,
} from "lucide-react";
import { NavLink } from "react-router-dom";

type AddNewDropdownProps = {
  projectId?: string;
  align?: "left" | "right";
};

const buildRoute = (projectId: string | undefined, kind: string) => {
  if (projectId) {
    return `/services/${projectId}/create/${kind}`;
  }

  return `/services/create/${kind}`;
};

export default function AddNewDropdown({ projectId, align = "right" }: AddNewDropdownProps) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement|null>(null);

  // Close on outside click
  useEffect(() => {
    const handler = (e:any) => {
      if (ref.current && !ref.current?.contains(e.target)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  return (
    <div className="relative inline-block" ref={ref}>
      {/* Button */}
      <button
        onClick={() => setOpen(!open)}
        className="flex items-center gap-2 bg-black text-white px-3 py-1.5 rounded-md text-sm hover:bg-gray-900 transition"
      >
        <Plus size={16} />
        Add new
      </button>

      {/* Dropdown */}
      {open && (
        <div className={`absolute ${align === "left" ? "left-0" : "right-0"} mt-2 w-64 bg-white rounded-md shadow-lg border z-50`}>
          <MenuItem to={buildRoute(projectId, "web")} icon={<Globe size={16} />} label="Web Service" onSelect={() => setOpen(false)} />
          <MenuItem to={buildRoute(projectId, "private")} icon={<Lock size={16} />} label="Private Service" onSelect={() => setOpen(false)} />
          <MenuItem to={buildRoute(projectId, "background-workers")} icon={<Server size={16} />} label="Background Worker" onSelect={() => setOpen(false)} />
          <MenuItem to={buildRoute(projectId, "cronjob")} icon={<Clock size={16} />} label="Cron Job" onSelect={() => setOpen(false)} />
          <MenuItem to={buildRoute(projectId, "redis")} icon={<Database size={16} />} label="Redis" onSelect={() => setOpen(false)} />
        </div>
      )}
    </div>
  );
}

function MenuItem({ icon, label, to, onSelect }:{icon:any, label: any, to: string, onSelect: ()=>void}) {
  return (
    <NavLink
      to={to}
      onClick={onSelect}
      className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
    >
      {icon}
      {label}
    </NavLink>
  );
}
