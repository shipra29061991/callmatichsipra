import { NavLink, useParams } from "react-router-dom";
import {
  Network,
  Settings,
  ChartNoAxesGantt,
  ScrollText,
  ChartLine,
  SquareChevronRight,
  ArrowLeft
} from "lucide-react";


export default function ServiceSidebar() {
  
  const {projectid, id} = useParams()

  const navSection = [
  {
    title: "",
    items: [
      { name: "DashBoard", icon: ChartNoAxesGantt, to: "" },
    ],
  },
  {
    title: "",
    items: [
      { name: "Events", icon: ChartNoAxesGantt, to: "details" },
      { name: "Settings", icon: Settings, to: "settings" },
    ],
  },
  {
    title: "Metrics",
    items: [
      { name: "Logs", icon: ScrollText, to: "logs" },
      { name: "Metrics", icon: ChartLine, to: "metrics" }
    ],
  },
  {
    title: "Manage",
    items: [
      { name: "Environments", icon: Network, to: "environments" },
      { name: "Shell", icon: SquareChevronRight, to: "shell" },
    ],
  },
];
  
  
  
  
  return (
    <aside className="w-64 bg-white px-4 py-6 hidden md:block">
      {/* Workspace Header */}
      {/* <div className="mb-8">
        <h1 className="text-lg font-semibold">CallMatic’s Workspace</h1>
      </div> */}

      {/* Navigation */}
      <nav className="space-y-8">
        <div className="flex items-center gap-2 px-4 py-3 border-b bg-white">
          <NavLink
            to={`/projects/${projectid}`}
          >
              <button
            className="p-1 rounded hover:bg-gray-100 transition"
            aria-label="Go back"
          >
            <ArrowLeft className="h-4 w-4 text-gray-600" />
          </button>
          <span className="text-sm font-medium text-gray-700">Project</span>

          </NavLink>
          
        </div>
        {id!=undefined&&
          <>
            {navSection.map((section) => (
          <div key={section.title}>
            {section.title!=""&&
                <p className="text-xs font-semibold text-gray-400 uppercase mb-3">
                    {section.title}
                </p>
            }
            

            <ul className="space-y-1">
              {section.items.map((item) => (
                <li key={item.name}>
                  {item.to=="logs"?
                    <NavLink
                    to={`${id}/${item.to}/`}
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
                  :
                  <NavLink
                    to={item.to!=""?`${id}/${item.to}`:`${id}`}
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
                  }
                  
                </li>
              ))}
            </ul>
          </div>
        ))}  
          </>
        }
        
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
  )
}