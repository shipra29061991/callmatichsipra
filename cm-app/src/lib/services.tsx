import type { CreateServiceRequest, ServiceUpdateRequest } from "../models/services";
import { apiFetch } from "./apiFetch";
import type { LogMessage } from "../models/services";
import type { LogSearchParams } from "../models/logs";
import { API_BASE } from "./constants";


export const getServices = async (id: string)=>{
    let res = await apiFetch(`/services/?projectId=${id}`,{
        method: "GET"
    })
    return res;
}

export const generateServiceNameFromRepo = (repo: string) => {
    const baseRepoName = extractRepoBaseName(repo);
    let sanitized = baseRepoName
        .toLowerCase()
        .replace(/[^a-z0-9.-]+/g, "-")
        .replace(/^-+/, "")
        .replace(/[^a-z0-9]+$/g, "")
        .replace(/-+/g, "-");

    if (!sanitized) {
        sanitized = "svc";
    }

    if (sanitized.length < 3) {
        const numericPrefix = Date.now().toString().slice(-Math.max(0, 3 - sanitized.length));
        sanitized = `${numericPrefix}${sanitized}`;
    }

    if (sanitized.length > 50) {
        sanitized = sanitized.slice(0, 50).replace(/[^a-z0-9]+$/g, "");
    }

    if (sanitized.length < 3) {
        sanitized = `${Date.now().toString().slice(-3)}${sanitized}`.slice(0, 50);
    }

    return sanitized;
}

const extractRepoBaseName = (repo: string) => {
    const trimmed = repo.trim().replace(/\.git$/i, "");
    if (!trimmed) {
        return "";
    }

    if (trimmed.includes("://")) {
        try {
            const parsed = new URL(trimmed);
            const parts = parsed.pathname.split("/").filter(Boolean);
            return parts[parts.length - 1] ?? "";
        } catch {
            return trimmed;
        }
    }

    if (trimmed.includes(":") && trimmed.startsWith("git@")) {
        const pathPart = trimmed.split(":")[1] ?? "";
        const parts = pathPart.split("/").filter(Boolean);
        return parts[parts.length - 1] ?? "";
    }

    const parts = trimmed.split("/").filter(Boolean);
    return parts[parts.length - 1] ?? trimmed;
}

export const createService = async (req: CreateServiceRequest)=>{
    let route = "/services/web";

    if (req.serviceType === "private") {
        route = "/services/private";
    } else if (req.serviceType === "job") {
        route = "/services/worker";
    } else if (req.serviceType === "cronjob") {
        route = "/services/cronjob";
    } else if (req.serviceType === "redis") {
        route = "/services/redis";
    }

    let res = await apiFetch(route,{
        method:"POST",
        body: JSON.stringify(req)
    })
    return res;
}



export const getServiceById = async(id: String)=>{
    let res = await apiFetch(`/services/${id}`,
        {
            method: "GET"
        }
    )
    
    return res;
}

export const deleteServiceById = async(id:String)=>{
  let res = await apiFetch(`/services/${id}`,{
    method: "DELETE"
  })

  return res;

}


export const getServiceEvents = async( id: String)=>{

    let res = await apiFetch(`/services/events/${id}`,
        {
            "method": "GET"
        }
    )
   
    return res;

}


export const deployLatestCommitApi = async( id: String)=>{
    
    let res = await apiFetch(`/services/deploy/${id}`,
        {
            "method": "GET"
        }
    )

   
    return res;

}


export const getServiceSettings = async(id: String) => {
    let res = await apiFetch(`/services/settings/${id}`,

        {
            "method": "GET"
        }
    )

    return res;

}


export const getServiceEnvs = async(id: String)=>{
    let res = await apiFetch(`/services/envs/${id}`,

        {
            "method": "GET"
        }
    )
    return res;
}



export const updateServiceEnvs= async(id: String, body: any)=>{
    let res = await apiFetch(`/services/envs/${id}`,

        {
            "method": "PUT",
            "body": JSON.stringify(body)
        }
    )

    return res;
}

export const updateServiceSettings = async(id: String, body: ServiceUpdateRequest, deploy: boolean ) => {

    let res = await apiFetch(`/services/settings/${id}/?deploy=${deploy}`,

        {
            "method": "PUT",
            "body": JSON.stringify(body)
        }
    )

    return res;

}


export const getServiceReplicaSet = async(id: String)=>{

  let res = await apiFetch(`/services/rs/${id}`,
    {
      "method": "GET"
    }
  )

  return res;

}

export const pauseService = async (id: string) => {
    return apiFetch(`/services/pause/${id}`, {
        method: "POST",
    })
}

export const unpauseService = async (id: string) => {
    return apiFetch(`/services/unpause/${id}`, {
        method: "POST",
    })
}

