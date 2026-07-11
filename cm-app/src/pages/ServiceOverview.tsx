import DeployEvents from "../components/DeployEvents"
import ReplicaSets from "./Replicasets"

export const ServiceOverview = ()=>{

    return (
        <div>
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
                {/* ReplicaSets */}
                <section>
                    <h2 className="text-lg font-semibold mb-3">ReplicaSets</h2>
                    <ReplicaSets />
                </section>

                {/* Deployment Events */}
                <section>
                    <h2 className="text-lg font-semibold mb-3">Deployment Events</h2>
                    <DeployEvents />
                </section>
            </div>
        </div>
    )
}


export default ServiceOverview