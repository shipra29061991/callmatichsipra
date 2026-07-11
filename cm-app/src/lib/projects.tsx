import type { CreateProjectDTO, GrantProjectAccessDTO, ProjectAccessDTO, ProjectInviteResponseDTO, ProjectResponseDTO } from "../models/projects";
import {apiFetch} from "./apiFetch";


export async function createProject(data: CreateProjectDTO): Promise<ProjectResponseDTO> {
  let res = await apiFetch("/projects", {
    method: "POST",
    body: JSON.stringify(data),
  });

  return res;

}


export async function listProjects(): Promise<ProjectResponseDTO[]> {
    let res = await apiFetch("/projects",{
        "method": "GET"
    })

    return res;

}

export async function listProjectAccess(projectId: number): Promise<ProjectAccessDTO[]> {
    let res = await apiFetch(`/projects/${projectId}/access`, {
        "method": "GET"
    })

    return res;
}

export async function inviteProjectUser(projectId: number, data: GrantProjectAccessDTO): Promise<ProjectInviteResponseDTO> {
    let res = await apiFetch(`/projects/${projectId}/invites`, {
        "method": "POST",
        "body": JSON.stringify(data)
    })

    return res;
}
