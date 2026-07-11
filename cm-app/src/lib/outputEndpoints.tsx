import { apiFetch } from "./apiFetch";
import type {
  OutputEndpoint,
  OutputEndpointPlugin,
  OutputEndpointRequest,
} from "../models/outputEndpoints";

export async function listOutputEndpointPlugins(): Promise<OutputEndpointPlugin[]> {
  return apiFetch("/output-endpoints/plugins", { method: "GET" });
}

export async function listOutputEndpoints(): Promise<OutputEndpoint[]> {
  return apiFetch("/output-endpoints", { method: "GET" });
}

export async function createOutputEndpoint(data: OutputEndpointRequest): Promise<OutputEndpoint> {
  return apiFetch("/output-endpoints", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export async function updateOutputEndpoint(
  id: number,
  data: OutputEndpointRequest
): Promise<OutputEndpoint> {
  return apiFetch(`/output-endpoints/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export async function deleteOutputEndpoint(id: number): Promise<void> {
  await apiFetch(`/output-endpoints/${id}`, {
    method: "DELETE",
  });
}
