import { NavLink } from "react-router-dom";
import {
  Folder,
  Bell,
  Settings,
  Send,
} from "lucide-react";

const navSection = [
  {
    title: "Projects",
    items: [
      { name: "Projects", icon: Folder, to: "/projects" },
    ],
  },
  {
    title: "Integrations",
    items: [
      { name: "Notifications", icon: Bell, to: "/notifications" },
      { name: "Logs", icon: Send, to: "/output-endpoints" },
    ],
  },
  {
    title: "Workspace",
    items: [
      { name: "Settings", icon: Settings, to: "/settings" },
    ],
  },
];

export default function Sidebar() {
  return (
    <aside className="w-64 bg-white border-r px-4 py-6 hidden md:block">
      {/* Workspace Header */}
      {/* <div className="mb-8">
        <h1 className="text-lg font-semibold">CallMatic’s Workspace</h1>
      </div> */}

      {/* Navigation */}
      <nav className="space-y-8">
        {navSection.map((section) => (
          <div key={section.title}>
            <p className="text-xs font-semibold text-gray-400 uppercase mb-3">
              {section.title}
            </p>

            <ul className="space-y-1">
              {section.items.map((item) => (
                <li key={item.name}>
                  <NavLink
                    to={item.to}
                    className={({ isActive }) =>
                      `flex items-center gap-3 px-3 py-2 rounded-md text-sm transition ${
                        isActive
                          ? "bg-purple-100 text-purple-700 font-medium"
                          : "text-gray-700 hover:bg-gray-100"
                      }`
                    }
                  >
                    <item.icon size={18} />
                    {item.name}
                  </NavLink>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </nav>

      {/* Footer */}
      {/* <div className="absolute bottom-6 left-4 right-4 text-sm text-gray-500">
        <div className="flex flex-col gap-2">
          <span className="cursor-pointer hover:text-gray-700">Changelog</span>
          <span className="cursor-pointer hover:text-gray-700">
            Contact support
          </span>
        </div>
      </div> */}
    </aside>
  );
}
