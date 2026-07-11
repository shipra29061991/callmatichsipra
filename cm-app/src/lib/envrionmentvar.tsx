
import { apiFetch } from "./apiFetch";
import type { Environment, EnvironmentVarCount, EnvironmentVariable } from "../models/envtypes";

/**
 * Create environment with variables
 */
export async function createEnvironment(data: {
  name: string;
  variables: EnvironmentVariable[];
  scope: string;
  projectId: string;
  serviceId: string;
}): Promise<void> {
  const res = await apiFetch("/environments", {
    method: "POST",
    body: JSON.stringify(data),
  });

  return res
 
}

export async function listEnvironments(): Promise<Environment[]> {
  const res = await apiFetch("/environments", {
    method: "GET",
  });


  return res;
}


export async function listEnvWithVarCount(data:{
  scope: string;
  projectId: string
}): Promise<EnvironmentVarCount[]> {
    const res = await apiFetch(`/envwithvarcount?scope=${data.scope}&projectId=${data.projectId}`, {
      "method": "GET"
    });

    return res;
  
}


export async function updateEnvironment(
  id: number,
  data: {
    name: string;
    variables: EnvironmentVariable[];
  }
): Promise<void> {
  const res = await apiFetch(`/environments/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });

  return res;
}

export async function deleteEnvironment(id: number): Promise<void> {
  const res = await apiFetch(`/environments/${id}`, {
    method: "DELETE",
  });

  return res;
}