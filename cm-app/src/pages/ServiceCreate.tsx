import { useState } from "react"
import ServiceDetailsForm from "../components/ServiceCreationForm"
import { createService } from "../lib/services"
import { useNavigate, useParams } from "react-router-dom"
import EnvironmentVariables from "../components/EnvironmentVariables"
import FancyLoader from "../components/FancyLoader"
import type { ServiceSettingsRequest } from "../models/services"
import SecretFiles from "../components/Secrets"
import RedisServiceForm from "../components/RedisServiceForm"


export function ServiceCreate(){
    const {projectid, kind} = useParams()
    const serviceKind = kind === "private" ? "private" : kind === "background-workers" ? "job" : kind === "cronjob" ? "cronjob" : kind === "redis" ? "redis" : "web"
    const titleKind = kind === "private" ? "Private" : kind === "background-workers" ? "Background Workers" : kind === "cronjob" ? "CronJob" : kind === "redis" ? "Redis" : "Web"

    const [data, setData] = useState<ServiceSettingsRequest>({
        name: "",
        gitCreds:"",
        gitRepo:"",
        gitBranch: "",
        containerType:"",
        serviceType: serviceKind,
        buildCmd:"",
        runCmd: "",
        instanceRequests: 0,
        instanceLimits: 0,
        servicePort:80,
        sourceRanges: ["0.0.0.0/0"],
        health: "/",
        dockerFile: "",
        maxConnections: 500,
        cronSchedule: "0 * * * *"

    })

    const [envs, setEnvs] = useState([])

    const [files, setFiles] = useState([])

    const [loading, setLoading] = useState(0)

    const incrementLoading = ()=>{
        setLoading(loading+1)
    }

    const decrementLoading = ()=>{
        setLoading(loading-1)
    }

    const navigate = useNavigate()

    const deployService = ()=>{
        
        var payload;

        if(projectid!=undefined){
            payload = {...data,
                         envs: envs,
                         projectId: projectid,
                         secrets: files,
                         instanceLimits: data.instanceRequests,
                         serviceType: serviceKind,
                         cronSchedule: data.cronSchedule
                        }
        }else{
            payload = {...data,
                         envs: envs,
                         secrets: files,
                         instanceLimits: data.instanceRequests,
                         serviceType: serviceKind,
                         cronSchedule: data.cronSchedule
                      }
        }

        incrementLoading()
        createService(payload).then((res)=>{
          if (projectid) {
            navigate(`/services/${projectid}/${res.serviceId}/`)
            return
          }

          navigate(`/services/${res.serviceId}/`)
        }).finally(()=>{
            decrementLoading()
        })
      }

    const hasSelectedRepo = data.gitRepo.trim().length > 0
    const isRedis = serviceKind === "redis"

    if (loading>0){
        return (
            <div className="flex-1 p-8">
                <FancyLoader></FancyLoader>
            </div>
            
        )
    }

    return (
        <div className="p-8 mb-4">
            <h1 className="text-2xl font-semibold mb-6">
                New {titleKind} Service
            </h1>
            {isRedis ? (
                <>
                    <RedisServiceForm
                        serviceobj={data}
                        setServiceObj={setData}
                        edit={true}
                        incrementLoading={incrementLoading}
                        decrementLoading={decrementLoading}
                    />

                    <div className="flex gap-3 mt-6 pb-4">
                        <button onClick={deployService} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                            Create Redis Instance
                        </button>
                    </div>
                </>
            ) : (
                <>
                    <ServiceDetailsForm
                        serviceobj={data}
                        setServiceObj={setData}
                        setEnvObjs={setEnvs}
                        edit={true}
                        incrementLoading={incrementLoading}
                        decrementLoading={decrementLoading}
                    ></ServiceDetailsForm>

                    {hasSelectedRepo && (
                <>
                    <SecretFiles
                        files={files}
                        setFiles={setFiles}
                        edit={true}
                    >
                    </SecretFiles>

                    <div className="bg-white border rounded-md p-6 mt-3">
                        <EnvironmentVariables
                            envs={envs}
                            setenvs={setEnvs}
                            edit={true}
                        >
                        </EnvironmentVariables>
                    </div>
                    <div className="flex gap-3 mt-6 pb-4">
                        <button onClick={deployService} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                            Deploy Service
                        </button>
                    </div>
                </>
            )}
                </>
            )}
        </div>

    )

}
