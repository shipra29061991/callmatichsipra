export type CreateProjectDTO = {
  name: string;
};

export type ProjectResponseDTO = {
  id: number;
  name: string;
};

export type ProjectPermission = "view" | "create" | "deploy";

export type ProjectAccessDTO = {
  userId: number;
  email: string;
  permission: ProjectPermission;
};

export type GrantProjectAccessDTO = {
  email: string;
  permission: ProjectPermission;
};

export type ProjectInviteResponseDTO = {
  projectId: number;
  email: string;
  permission: ProjectPermission;
};
