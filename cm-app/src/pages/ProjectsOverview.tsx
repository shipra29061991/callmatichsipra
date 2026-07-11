import { CheckCircle, XCircle, Plus } from "lucide-react";
import AddNewDropdown from "../components/AddButton";
import { useEffect, useState } from "react";
import CreateProjectModal from "../components/CreateProjectModal";
import type   { ProjectResponseDTO } from "../models/projects";
import FancyLoader from "../components/FancyLoader";
import { listProjects } from "../lib/projects";
import type { Environment } from "../models/envtypes";
import { listEnvironments } from "../lib/envrionmentvar";
import { NavLink } from "react-router-dom";

type Project = {
  name: string;
  status: "running" | "none" | "error";
  label: string;
};

// const projects: Project[] = [
//   { name: "CCS", status: "running", label: "All services are up and running" },
//   { name: "ConsoleApp", status: "none", label: "No active services" },
//   { name: "StateLLM", status: "running", label: "All services are up and running" },
//   { name: "Redis", status: "running", label: "All services are up and running" },
//   { name: "Utility", status: "error", label: "Production" },
//   { name: "Website", status: "running", label: "All services are up and running" },
//   { name: "PostProcessing", status: "running", label: "All services are up and running" },
//   { name: "CRM", status: "running", label: "All services are up and running" },
//   { name: "Telephony", status: "running", label: "All services are up and running" },
//   { name: "Services", status: "none", label: "No active services" },
//   { name: "Backend", status: "running", label: "All services are up and running" },
//   { name: "Frontend", status: "running", label: "All services are up and running" },
//   { name: "CronJobs", status: "running", label: "All services are up and running" },
// ];

function StatusBadge({ status, label }: { status: Project["status"]; label: string }) {
  if (status === "running") {
    return (
      <div className="flex items-center gap-2 bg-green-100 text-green-700 px-3 py-1 rounded-md text-sm w-fit">
        <CheckCircle size={16} />
        {label}
      </div>
    );
  }

  if (status === "error") {
    return (
      <div className="flex items-center gap-2 bg-red-100 text-red-700 px-3 py-1 rounded-md text-sm w-fit">
        <XCircle size={16} />
        {label}
      </div>
    );
  }

  return (
    <div className="bg-gray-100 text-gray-600 px-3 py-1 rounded-md text-sm w-fit">
      {label}
    </div>
  );
}

export default function ProjectsOverview() {

  const [createproject, setCreateProject] = useState(false)
  const [loading, setLoading] = useState(true)
  const [projects, setProjects] = useState<ProjectResponseDTO[]>([]);

  useEffect(()=>{
    listProjects().then((res)=>{
      setProjects(res)
    }).finally(()=>{
      setLoading(false)
    })
  },[])

  const closeCreateProject = ()=>{
    setCreateProject(false);
    setLoading(true);
    listProjects().then((res)=>{
      setProjects(res)
    }).finally(()=>{
      setLoading(false)
    })
  }

  if(loading){
    return <FancyLoader text="Loading Projects ..."></FancyLoader>
  }

  

  return (
    <div className="p-8">
      {/* Header */}
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-semibold">Overview</h1>
      </div>

      {/* Projects Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
        {projects.map((project) => (
          <NavLink to={`/projects/${project.id}`}>
            <div
              key={project.name}
              className="border rounded-lg p-4 hover:shadow-md transition"
            >
              <h2 className="font-medium mb-3">{project.name}</h2>
              <StatusBadge status={"running"} label={"All services are up and running"} />
            </div>
          </NavLink>
          
        ))}

        {/* Create New Project */}
        <div 
          className="border border-dashed rounded-lg p-4 flex items-center justify-center text-gray-500 hover:border-gray-400 cursor-pointer"
          onClick={()=>{setCreateProject(true)}}
        >
          + Create new project
        </div>
      </div>

      {/* Ungrouped Services */}
      {/* <div className="mt-10">
        <h2 className="font-semibold mb-4">Ungrouped Services</h2>

        <div className="flex gap-4 text-sm">
          <span className="text-purple-600 font-medium cursor-pointer">
            Active (2)
          </span>
          <span className="text-gray-500 cursor-pointer">
            Suspended (11)
          </span>
          <span className="text-gray-500 cursor-pointer">
            All (13)
          </span>
        </div>
      </div> */}

      <CreateProjectModal
        open={createproject}
        onClose={closeCreateProject}
      >
      </CreateProjectModal>
    </div>
  );
}
