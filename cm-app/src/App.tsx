
import './App.css'
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import { AuthProvider } from './auth/AuthProvider';
import { ProtectedRoute } from './auth/Protected';
import { ToastProvider } from "./components/toast/ToastContext";
import ToastContainer from "./components/toast/ToastContainer";
import ApiErrorListener from './components/toast/ApiErrorListener';

import { Dashboard } from './Dashboard';
import AuthPage from './auth/Authpage';
import ProjectsOverview from './pages/ProjectsOverview';
import EnvironmentGroupsPage from './pages/EnvironmentGroups';
import { CreateEnvGroups } from './pages/CreateEnvGroups';
import ProjectDetail from './pages/ProjectDetail';
import SettingsPage from './pages/Settings';
import PrivatekeyPage from './pages/SettingsGit';
import { ServiceDashboard } from './pages/ServiceDashboard';
import DeployEvents from './components/DeployEvents';
import { ServiceCreate } from './pages/ServiceCreate';
import { PodLogsViewer } from './pages/ServiceLogsViewer';
import { ServiceDetailDashboard } from './pages/ServiceDetailsDashboard';
import { ServiceSettings } from './pages/ServiceSettings';
import PodTerminal from './components/PodShell';
import DeploymentMetrics from './pages/ServiceMetrics';
import { ServiceEnvironments } from './pages/ServiceEnvironments';
import AuthCallback from './auth/SetToken';
import ServiceOverview from './pages/ServiceOverview';
import { ServiceProvider } from './contexts/ServiceContext';
import SignupCard from './auth/Signup';
import VerifyEmail from './auth/VerifyEmail';
import NotificationChannelsPage from './pages/NotificationChannels';
import OutputEndpointsPage from './pages/OutputEndpoints';
import CompanyUsersPage from './pages/CompanyUsers';



function NotFound() {
  return <h1>404 – Page Not Found</h1>;
}


export default function App() {
return (
      
    <AuthProvider>
        <ToastProvider>
            
            <ApiErrorListener></ApiErrorListener>
            <ToastContainer />
            <BrowserRouter>
                <Routes>
                    <Route path="/login" element={<AuthPage />} />
                    <Route path="/signup" element={<SignupCard />} />
                    <Route path="/verify-email" element={<VerifyEmail />} />
                    <Route path="/login/callback" element={<AuthCallback></AuthCallback>}></Route>
                    
                    <Route path='/' element={<ProtectedRoute></ProtectedRoute>}>
                        <Route
                            path=""
                            element={<Dashboard/>}
                        >
                            <Route path="projects" element={<ProjectsOverview></ProjectsOverview>} />
                            <Route path="projects/:id" element={<ProjectDetail></ProjectDetail>}/>
                            <Route path="env-groups" element={<EnvironmentGroupsPage scope='global'></EnvironmentGroupsPage>} />
                            <Route path="new/env-groups/:scope/:projectId?/" element={<CreateEnvGroups></CreateEnvGroups>} />
                            <Route path="settings" element={<SettingsPage></SettingsPage>}></Route>
                            <Route path="settings/users" element={<CompanyUsersPage></CompanyUsersPage>}></Route>
                            <Route path="notifications" element={<NotificationChannelsPage></NotificationChannelsPage>}></Route>
                            <Route path="output-endpoints" element={<OutputEndpointsPage></OutputEndpointsPage>}></Route>
                            <Route path="private-key/:id?" element={<PrivatekeyPage></PrivatekeyPage>}></Route>
                            <Route path="" element={<ProjectsOverview></ProjectsOverview>}></Route>
                        </Route>
                        <Route
                            path="/services/:projectid/"
                            element={
                                <ServiceDashboard></ServiceDashboard>
                            
                            }                
                        >
                            <Route path=":id?"
                                element={<ServiceDetailDashboard></ServiceDetailDashboard>}
                            >
                                <Route path="" element={<ServiceOverview></ServiceOverview>}></Route>
                                <Route path="details/" element={<DeployEvents></DeployEvents>}></Route>
                                <Route path="logs/:version?/:podid?" element={<PodLogsViewer></PodLogsViewer>}></Route>
                                <Route path="shell/" element={<PodTerminal></PodTerminal>}></Route>
                                <Route path="metrics/" element={<DeploymentMetrics></DeploymentMetrics>}></Route>
                                <Route path="settings/" element={<ServiceSettings></ServiceSettings>}></Route>
                                <Route path="environments/" element={<ServiceEnvironments></ServiceEnvironments>}></Route>
                            </Route>
                            <Route path="create/:kind?" element={<ServiceCreate></ServiceCreate>} />
                            
                        </Route>
                        <Route path="/services/create/:kind?" element={<ServiceCreate></ServiceCreate>} />
                        <Route path="*" element={<NotFound />} />
                        
                    </Route>
                    
                    
                </Routes>
            </BrowserRouter>
        </ToastProvider>
    </AuthProvider>
    
);
}
