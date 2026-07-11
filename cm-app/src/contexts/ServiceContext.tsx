import React, { createContext, useContext, useEffect, useState } from "react";
import type { ServiceHeaderDTO } from "../models/services";
import { getServiceById } from "../lib/services";
import { useParams } from "react-router-dom";

export type ServiceContextType = {
  service?: ServiceHeaderDTO;
  loading: boolean;
  error?: string;
};

const ServiceContext = createContext<ServiceContextType|null>(null);

export const useServiceContext = () => useContext(ServiceContext);
// export function useServiceContext() {
//    const ctx = useContext(ServiceContext)

//     if (!ctx) {
//         throw new Error("useAuth must be used within AuthProvider");
//     }

//     return ctx;
// }

export const ServiceProvider: React.FC<{ id?: string; children: React.ReactNode }> = ({ id, children }) => {
  const params = useParams();
  const serviceId = id ?? (params.id as string | undefined);

  const [service, setService] = useState<ServiceHeaderDTO | undefined>(undefined);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | undefined>(undefined);

  useEffect(() => {
    let mounted = true;
    async function load() {
      if (!serviceId) return;
      setLoading(true);
      try {
        const res = await getServiceById(serviceId as any);
        if (!mounted) return;
        setService(res as ServiceHeaderDTO);
      } catch (err: any) {
        if (!mounted) return;
        setError(err?.message || String(err));
      } finally {
        if (!mounted) return;
        setLoading(false);
      }
    }

    load();

    return () => {
      mounted = false;
    };
  }, [serviceId]);

  return (
    <ServiceContext.Provider value={{ service, loading, error }}>
      {children}
    </ServiceContext.Provider>
  );
};
