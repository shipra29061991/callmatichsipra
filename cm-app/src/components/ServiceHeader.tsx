import {
  Globe,
  Copy,
  ChevronDown,
  GitBranch,
  GlobeLock
} from "lucide-react";
import { useEffect, useState } from "react";
import type { ServiceHeaderDTO } from "../models/services";
import { deployLatestCommitApi, getServiceById } from "../lib/services";
import { NavLink, useNavigate, useParams } from "react-router-dom";
import DeployButton from "./DeployButton";
import FancyLoader from "./FancyLoader";
import { useServiceContext } from "../contexts/ServiceContext";

export default function ServiceHeaderCard() {

  const {projectid,id} = useParams()

  // const [details, setDetails] = useState<ServiceHeaderDTO|undefined>(undefined)
  const [open, setOpen] = useState(false);

  const [loading, setLoading] = useState(false)

  const [headerLoading, setHeaderLoading] = useState(false)

  const {service} = useServiceContext()

  // useEffect(()=>{
  //   if(id!=undefined){
  //     setHeaderLoading(true)
  //     getServiceById(id).then((res)=>{
  //       setDetails(res)
  //     }).finally(()=>{
  //       setHeaderLoading(false)
  //     })
  //   }
  // },[id])

  const navigate = useNavigate();

  const deployLatestCommit = ()=>{
    if(id!=undefined){
      setLoading(true)
      deployLatestCommitApi(id).then((res)=>{
      setLoading(false)
      setOpen(false)
      navigate(`/services/${projectid}/${id}/logs/${res.version}`)
    })
    }
  }


  

  if(headerLoading){

    return (
      <div className="bg-white rounded-md p-6 flex-1">
        <FancyLoader></FancyLoader>
      </div>
    )

  }
  
  return (
    <div className="bg-white rounded-md p-6 flex justify-between items-start">
      {/* Left */}
      <div className="space-y-3">
        {/* Service Type */}
        <div className="flex items-center gap-2 text-xs text-gray-500 uppercase">
          {service?.type=="web"&&
          <>
            <Globe size={14} />
            Web Service
          </>
          }
          {service?.type=="private"&&
            <>
              <GlobeLock size={14}></GlobeLock>
              Private Service
            </>
          }
          {service?.type=="redis"&&
            <>
              <GlobeLock size={14}></GlobeLock>
              Redis
            </>
          }
        </div>

        {/* Name + Tags */}
        <div className="flex items-center gap-3">
          <h1 className="text-2xl font-semibold">{service?.name}</h1>

          <span className="px-2 py-0.5 text-xs bg-gray-100 rounded">
            {service?.containertype}
          </span>

          {/* <span className="px-2 py-0.5 text-xs bg-purple-100 text-purple-700 rounded">
            Standard
          </span> */}
        </div>

        {/* Service ID */}
        <div className="flex items-center gap-2 text-sm text-gray-600">
          <span>Service ID:</span>
          <span className="font-mono">
            {service?.deployment_name}
          </span>
          <Copy
            size={14}
            className="cursor-pointer text-gray-400 hover:text-gray-600"
          />
        </div>

        {/* Repo */}
        {service?.repo && service?.repo !== "redis" && (
          <div className="flex items-center gap-2 text-sm text-gray-700">
            <GitBranch size={14} />
            <span>{service?.repo}</span>
            <span className="text-gray-400">•</span>
            <span className="text-purple-600">{service?.branch}</span>
          </div>
        )}

        {/* URL */}
        {service?.public_url && (
          <div className="flex items-center gap-2 text-sm">
            <Globe size={14} />
            <a
              href="#"
              className="text-purple-600 hover:underline"
            >
              {service?.public_url}
            </a>
            <Copy
              size={14}
              className="cursor-pointer text-gray-400 hover:text-gray-600"
            />
          </div>
        )}
        {service?.private_url && (
          <div className="flex items-center gap-2 text-sm">
            <GlobeLock size={14}></GlobeLock>
            <a
              href="#"
              className="text-purple-600 hover:underline"
            >
              {service?.private_url}
            </a>
            <Copy
              size={14}
              className="cursor-pointer text-gray-400 hover:text-gray-600"
            />
          </div>
        )}
        {service?.type === "redis" && (
          <div className="text-sm text-gray-700">
            Max connections: <span className="font-medium">{service?.max_connections ?? 0}</span>
          </div>
        )}
      </div>

      {/* Right */}
      <div className="flex items-center gap-3">
        {/* Connect */}
        <NavLink to={`shell/${id}`}>
            <button className="flex items-center gap-2 px-4 py-2 border rounded-md text-sm hover:bg-gray-50">
              Connect
            </button>

        </NavLink>
        

        {/* Manual Deploy */}
        <DeployButton
          deployLatestCommit={deployLatestCommit}
          deploySpecificCommit={()=>{}}
          restartService={()=>{}}
          open={open}
          setOpen={setOpen}
          loading={loading}
        ></DeployButton>
      </div>
    </div>
  );
}
