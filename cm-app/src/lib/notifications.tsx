import { apiFetch } from "./apiFetch";
import type {
  CreateNotificationDestinationRequest,
  NotificationAppDescriptor,
  NotificationDestination,
  NotificationOAuthConnectResponse,
} from "../models/notifications";

export async function listNotificationApps(): Promise<NotificationAppDescriptor[]> {
  return apiFetch("/notifications/apps", { method: "GET" });
}

export async function listNotificationDestinations(): Promise<NotificationDestination[]> {
  return apiFetch("/notifications/destinations", { method: "GET" });
}

export async function createNotificationDestination(
  data: CreateNotificationDestinationRequest
): Promise<NotificationDestination> {
  return apiFetch("/notifications/destinations", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export async function updateNotificationDestination(
  id: number,
  data: CreateNotificationDestinationRequest
): Promise<NotificationDestination> {
  return apiFetch(`/notifications/destinations/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

export async function deleteNotificationDestination(id: number): Promise<void> {
  await apiFetch(`/notifications/destinations/${id}`, {
    method: "DELETE",
  });
}

export async function beginNotificationOAuth(id: number, returnUrl?: string): Promise<NotificationOAuthConnectResponse> {
  const query = returnUrl ? `?returnUrl=${encodeURIComponent(returnUrl)}` : "";
  return apiFetch(`/notifications/destinations/${id}/oauth/connect${query}`, {
    method: "POST",
  });
}
