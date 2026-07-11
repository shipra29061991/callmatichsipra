import { Outlet } from "react-router-dom";
import ServiceSidebar from "../components/ServiceSidebar";
import ServiceHeaderCard from "../components/ServiceHeader";


export function ServiceDashboard() {

    return (
        <div className="flex h-screen w-full">
            {/* Sidebar */}
            <ServiceSidebar></ServiceSidebar>
            <Outlet></Outlet>
            {/* Main Content */}
            
      </div>
    );
}