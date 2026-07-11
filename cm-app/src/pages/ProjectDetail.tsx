import { useEffect, useState } from "react";
import type { ServiceListItemDTO } from "../models/services";
import { ServicesList } from "../components/ServicesList";
import EnvironmentGroupsPage from "./EnvironmentGroups";
import { useParams } from "react-router-dom";
import { deleteServiceById, getServices } from "../lib/services";
import FancyLoader from "../components/FancyLoader";


type TabKey = "all" | "services" | "envs";

export default function ProjectDetail() {

  const {id} = useParams()

  const [activeTab, setActiveTab] = useState<TabKey>("services");

  const [services, setServices] = useState<ServiceListItemDTO[]>([])

  const [loading, setLoading] = useState(true)

  useEffect(()=>{
    if(id!=undefined){
      
      getServices(id).then((res)=>{
        setLoading(false)
        setServices(res)
    })
    }
    
  },[id])


  const deleteService = (svcid: String)=>{
    setLoading(true)
    deleteServiceById(svcid).then(()=>{
      getServices(id).then((res)=>{
        setLoading(false)
        setServices(res)
      })
    }
    )
  }

  if (loading){
    return (
      <div className="w-full bg-white rounded-xl border border-gray-200">
        <FancyLoader></FancyLoader>
      </div>
    )
  }

  return (
    <div className="w-full bg-white rounded-xl border border-gray-200">
      {/* Tabs */}
      <div className="flex items-center gap-6 px-6 pt-4 text-sm font-medium">
        <Tab
          label="Services"
          count={services.length}
          isActive={activeTab === "services"}
          onClick={() => setActiveTab("services")}
        />
        <Tab
          label="Env Groups"
          count={0}
          isActive={activeTab === "envs"}
          onClick={() => setActiveTab("envs")}
        />

        {/* <div className="ml-auto text-gray-400">
          <MoreHorizontal size={18} />
        </div> */}
      </div>

      {/* Search */}
      {/* <div className="px-6 py-4">
        <div className="relative">
          <Search
            size={16}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400"
          />
          <input
            type="text"
            placeholder="Search resources in Production"
            className="w-full rounded-md border border-gray-300 pl-9 pr-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-violet-500"
          />
        </div>
      </div> */}

      {/* Content */}
      <div className="px-6 pb-4">
        {/* For now, render the same component for all tabs */}
        {activeTab === "services" && <ServicesList projectId={id} services={services} deleteService={deleteService}></ServicesList>}
        {activeTab === "envs" && <EnvironmentGroupsPage scope="project" projectId={id}></EnvironmentGroupsPage>}
      </div>
    </div>
  );
}

/* ---------- Sub Components ---------- */

function Tab({
  label,
  count,
  isActive,
  onClick,
}: {
  label: string;
  count: number;
  isActive: boolean;
  onClick: () => void;
}) {
  return (
    <button
      onClick={onClick}
      className={`flex items-center gap-1 border-b-2 pb-2 text-sm transition-colors ${
        isActive
          ? "border-violet-600 text-violet-600"
          : "border-transparent text-gray-500 hover:text-gray-700"
      }`}
    >
      {label}
      <span className="text-xs bg-gray-100 text-gray-600 rounded px-1">
        {count}
      </span>
    </button>
  );
}
