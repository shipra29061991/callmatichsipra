import { useState } from "react";
import EnvironmentCreationHeader from "../components/EnvironmentGroupHeader";
import EnvironmentVariables from "../components/EnvironmentVariables";
import FancyLoader from "../components/FancyLoader";
import { createEnvironment } from "../lib/envrionmentvar";
import { useNavigate, useParams } from "react-router-dom";
import type { Environment, EnvironmentVariable } from "../models/envtypes";
import { useToast } from "../components/toast/ToastContext";

export function CreateEnvGroups(){

    const { showToast } = useToast();

    const {scope, projectId, serviceId} = useParams()

    const [loading, setLoading] = useState(false)

    const [envs, setenvs] = useState<EnvironmentVariable[]>([{"key": "", "value": "", is_secret: false}])

    const [name, setName] = useState<string>("")

    const navigate = useNavigate()

    function validateEnvironment(env: Environment): {
                                                        valid: boolean;
                                                        errors: string[];
                                                    } {
        const errors: string[] = [];

        // Validate environment name
        if (!env.name || env.name.trim().length === 0) {
            errors.push("Environment name cannot be empty");
        }

        // Validate variables
        if (env.variables) {
            env.variables.forEach((variable, index) => {
            if (!variable.key || variable.key.trim().length === 0) {
                errors.push(`Variable #${index + 1}: key is required`);
            }

            if (variable.value === undefined || variable.value === null) {
                errors.push(`Variable #${index + 1}: value is required`);
            }
            });
        }

        return {
            valid: errors.length === 0,
            errors,
        };
    }

    const createEnv = ()=>{

        const environment  = {
                                name: name,
                                variables: envs,
                                scope: scope ?? "",
                                projectId: projectId ?? "",
                                serviceId: serviceId ?? ""
                             }
        const { valid, errors } = validateEnvironment({
                                                        ...environment,
                                                        id: NaN
                                                      });
        if (!valid) {
            errors.forEach((err) => showToast(err));
            return;
        }

        setLoading(true)
        createEnvironment(environment).then((res)=>{
            if(scope=="global"){
                navigate("/env-groups")
            }
            
        }).finally(()=>{
            setLoading(false)
        })
        

    }


    if(loading){
        return (
            <FancyLoader
                text="Creating Environment"
            >
            </FancyLoader>
        )
    }

    return(
        <div className="p-8">
            <div className="mb-3">
                <EnvironmentCreationHeader
                    name={name}
                    setName={setName}
                ></EnvironmentCreationHeader>
            </div>
            <div>
                <EnvironmentVariables
                    envs={envs}
                    edit={true}
                    setenvs={setenvs}
                ></EnvironmentVariables>
            </div>

            <div className="flex gap-3 mt-6">
                <button onClick={createEnv} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                        Create Environment
                </button>
            </div>
            
        </div>
        
    )

}