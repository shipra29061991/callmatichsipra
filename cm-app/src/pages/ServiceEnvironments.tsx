import { useEffect, useState } from "react"
import ServiceDetailsForm from "../components/ServiceCreationForm";
import FancyLoader from "../components/FancyLoader";
import { getServiceEnvs, getServiceSettings, updateServiceEnvs, updateServiceSettings } from "../lib/services";
import { useNavigate, useParams } from "react-router-dom";
import EnvironmentVariables from "../components/EnvironmentVariables";
import SecretFiles from "../components/Secrets";

export function ServiceEnvironments(){

    const [edit, setEdit] = useState(false)

    const[envs, setenvs] = useState([])

    const[files, setFiles] = useState([])

    const [envid, setEnvid] = useState("")

    const [loading, setLoading] = useState(true)

    const {id, projectid} = useParams()

    useEffect(()=>{
        if(id!=undefined){
            getServiceEnvs(id).then((res)=>{
                setenvs(res.variables)
                setFiles(res.secrets)
                setEnvid(res.id)
            }).finally(()=>{
                setLoading(false)
            })
        }
        
    },[id])

    const navigate = useNavigate()

    const save = (deploy)=>{
        
        if(id!=undefined){
            setLoading(true)
            updateServiceEnvs(id, {
                id: envid,
                variables: envs,
                secrets: files,
                deploy: deploy
            }).then((res)=>{
            if(deploy){
                setEdit(false)
                navigate(`/services/${projectid}/${id}/logs/${res.version}`)
            }else{
                setEdit(false)
                getServiceEnvs(id).then((res)=>{
                    setenvs(res.variables)
                    setFiles(res.secrets)
                    setEnvid(res.id)
                }).finally(()=>{
                    setLoading(false)
                })
            }
        })
        }
        
    
    }


    if(loading){
        return (
            <FancyLoader></FancyLoader>
        )
    }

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
            <EnvironmentVariables
                envs={envs}
                setenvs={setenvs}
                edit={edit}
            >

            </EnvironmentVariables>
            
            <SecretFiles
                files={files}
                setFiles={setFiles}
                edit={edit}
            >
            </SecretFiles>


        </div>
    )

}