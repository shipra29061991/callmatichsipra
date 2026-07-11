import { Outlet, useParams } from "react-router-dom";
import ServiceHeaderCard from "../components/ServiceHeader";
import { ServiceProvider } from "../contexts/ServiceContext";

export function ServiceDetailDashboard(){

    const {id} = useParams()

    return (
        <main className="flex-1">
            <ServiceProvider id={id}>
                <div className="mb-3">
                  <ServiceHeaderCard></ServiceHeaderCard>
                </div>
                <Outlet></Outlet>
            </ServiceProvider>
              
        </main>
    )

}