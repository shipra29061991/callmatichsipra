
import { useEffect } from "react";
import HeaderMenu from "../components/Header";
import { useAuth } from "./AuthProvider";
import { Navigate, Outlet } from "react-router-dom";

export function ProtectedRoute() {
  const { token, setToken } = useAuth();

 useEffect(() => {
    const handler = (e: any) => {
      setToken("")
    };

    window.addEventListener("app:logout", handler);
    return () => window.removeEventListener("app:logout", handler);
  }, []);


  useEffect(() => {
    const handler = (e: any) => {
      const newtoken = localStorage.getItem("token")
      if (newtoken!=null){
        setToken(newtoken)
      }
      
    };

    window.addEventListener("app:refreshtoken", handler);
    return () => window.removeEventListener("app:logout", handler);
  }, []);



  if (!token) return <Navigate to="/login" replace />;
  return (
     <div className="h-screen w-full">
      <HeaderMenu></HeaderMenu>
      <Outlet></Outlet>
     </div>
  ) 
  
}
