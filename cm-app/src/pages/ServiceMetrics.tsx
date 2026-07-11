import { useParams } from "react-router-dom";
import { DeploymentCPUChart } from "../components/DeploymentCpuMetrics";
import { DeploymentMemoryChart } from "../components/DeploymentMemoryMetrics";
import { DeploymentNetworkChart } from "../components/DeploymentNetworkUnits";

export default function DeploymentMetrics() {

  const {id} = useParams()

  return (
    <>
        {id!=undefined&&

            <div className="grid grid-cols-1 gap-6">
                <DeploymentCPUChart
                    id={id}
                />
                <DeploymentMemoryChart
                    id={id}
                />
                <DeploymentNetworkChart
                    id={id}
                ></DeploymentNetworkChart>
            </div>
        }
    
    </>
    
    
  )
}