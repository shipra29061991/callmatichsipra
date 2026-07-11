import { useEffect, useState } from "react"
import ServiceDetailsForm from "../components/ServiceCreationForm";
import FancyLoader from "../components/FancyLoader";
import { getServiceSettings, updateServiceSettings } from "../lib/services";
import { useNavigate, useParams } from "react-router-dom";
import type { ServiceUpdateRequest } from "../models/services";
import RedisServiceForm from "../components/RedisServiceForm";

export function ServiceSettings(){

    const [edit, setEdit] = useState(false)

    const [data, setData] = useState<ServiceUpdateRequest|undefined>(undefined);

    const [loading, setLoading] = useState(0)

    const {id, projectid} = useParams()

    const incrementLoading = ()=>{
        setLoading(loading+1)
    }

    const decrementLoading = ()=>{
        setLoading(loading-1)
    }

    useEffect(()=>{
        if(id!=undefined){
            incrementLoading()
            getServiceSettings(id).then((res)=>{
                setData(res)
            }).finally(()=>{
                decrementLoading()
            })  
        }
        
    },[id])

    const navigate = useNavigate()

    const save = (deploy: any)=>{

        if (data!=undefined&&id!=undefined){

            incrementLoading()
            updateServiceSettings(id,data, deploy).then((res)=>{
                if(deploy){
                    setEdit(false)
                    navigate(`/services/${projectid}/${id}/logs/${res.version}`)
                }else{
                    setEdit(false)
                    getServiceSettings(id).then((res)=>{
                        setData(res)
                    }).finally(()=>{
                        decrementLoading()
                    })
                }
            })

        }
        

    }


    if(loading>0){
        return (
            <FancyLoader></FancyLoader>
        )
    }

    const advancedSettings = [
        {
            key: "autoScaling" as const,
            label: "Auto scaling",
            description: "Automatically scale service replicas based on workload."
        },
        {
            key: "autoDeploy" as const,
            label: "Auto deploy",
            description: "Deploy updates automatically when new changes are available."
        },
        {
            key: "prPreviews" as const,
            label: "PR previews",
            description: "Create preview environments for pull requests."
        },
        {
            key: "notifications" as const,
            label: "Notifications",
            description: "Send service activity and deployment notifications."
        },
    ]

    return (
        <div className="p-8">
            <div className="flex items-center justify-end mb-2">
                {edit?
                <>
                    <button onClick={()=>{save(false)}} className="flex items-center gap-2 px-3 py-2 border rounded-md mr-2 text-sm bg-purple-700 text-white hover:bg-purple-800 cursor-pointer">
                        Save
                    </button>
                    <button onClick={()=>{save(true)}} className="flex items-center gap-2 px-3 py-2 border rounded-md mr-2 text-sm bg-purple-700 text-white hover:bg-purple-800 cursor-pointer">
                        Save & Deploy
                    </button>
                    <button onClick={()=>{setEdit(false)}} className="flex items-center gap-2 px-3 py-2 border rounded-md mr-2 text-sm  bg-purple-700 text-white hover:bg-purple-800 cursor-pointer">
                        Cancel
                    </button>
                
                </>:
                <>
                    <button onClick={()=>{setEdit(true)}} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm bg-purple-700 text-white hover:bg-purple-800 cursor-pointer">
                        Edit
                    </button>
                </>
                }
                
            </div>
            {data!=undefined&&
                <>
                    {data.serviceType === "redis" ? (
                    <RedisServiceForm
                        serviceobj={data}
                        setServiceObj={setData}
                        edit={edit}
                        incrementLoading={incrementLoading}
                        decrementLoading={decrementLoading}
                    />
                    ) : (
                    <ServiceDetailsForm
                        serviceobj={data}
                        setServiceObj={setData}
                        edit={edit}
                        incrementLoading={incrementLoading}
                        decrementLoading={decrementLoading}
                    ></ServiceDetailsForm>
                    )}
                </>
            }

            {data!=undefined&&
                <div className="mt-6 rounded-md border bg-white p-6">
                    <div className="mb-4">
                        <h2 className="text-lg font-semibold text-gray-900">Advanced Settings</h2>
                        <p className="mt-1 text-sm text-gray-500">
                            Configure optional service behaviors.
                        </p>
                    </div>

                    <div className="space-y-4">
                        {advancedSettings.map((setting) => (
                            <label
                                key={setting.key}
                                className={`flex items-start justify-between gap-4 rounded-md border p-4 ${edit ? "cursor-pointer" : ""}`}
                            >
                                <div>
                                    <div className="text-sm font-medium text-gray-900">{setting.label}</div>
                                    <div className="mt-1 text-sm text-gray-500">{setting.description}</div>
                                </div>

                                <input
                                    type="checkbox"
                                    className="mt-1 h-4 w-4 rounded border-gray-300 text-purple-700 focus:ring-purple-300"
                                    checked={Boolean(data[setting.key])}
                                    disabled={!edit}
                                    onChange={(e)=>{
                                        setData({
                                            ...data,
                                            [setting.key]: e.target.checked,
                                        })
                                    }}
                                />
                            </label>
                        ))}
                    </div>
                </div>
            }
            
            <div className="flex gap-3 mt-6">
                <button onClick={()=>{}} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                    Delete Service
                </button>
                <button onClick={()=>{}} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                    Suspend Service
                </button>
            </div>
        </div>
    )

}
