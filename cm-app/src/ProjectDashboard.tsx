import {Outlet} from "react-router-dom";
import Sidebar from "./components/Sidebar";

export function ProjectDashboard() {

    return (
           <div className="flex h-screen w-full">
            {/* Sidebar */}
            <Sidebar />

            {/* Main Content */}
            <main className="flex-1 overflow-y-auto">
            {/* <Routes>
                <Route path="/" element={<ProjectsOverview />} />
                <Route path="/projects" element={<ProjectsOverview />} />
                <Route path="/env-groups" element={<EnvironmentGroupsPage></EnvironmentGroupsPage>} />
            </Routes> */}
            <Outlet></Outlet>
            </main>
      </div>
    );
}