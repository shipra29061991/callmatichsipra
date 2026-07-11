import type { EnvironmentVariable, SecretFile } from "./envtypes";

export type Service = {
  name: string;
  status: "Deployed" | "Failed";
  runtime: string;
  region: string;
  updated: string;
};


export type CreateServiceRequest = {
  name: string;
  gitCreds: string;
  gitRepo: string;
  gitBranch: string;
  containerType: string;
  buildCmd: string;
  runCmd: string;
  instanceRequests: number; // InstanceRequestsID
  instanceLimits: number;   // InstanceLimitsID
  serviceType: string;
  envs?: EnvironmentVariable[];
  secrets?: SecretFile[];
  servicePort: number;
  sourceRanges: string[];
  projectId?: string;
  health?: string;
  cronSchedule?: string;
  maxConnections?: number;
};


export type ServiceSettingsRequest = {
  name: string;
  gitCreds: string;
  gitRepo: string;
  gitBranch: string;
  containerType: string;
  buildCmd: string;
  runCmd: string;
  instanceRequests: number; // InstanceRequestsID
  instanceLimits: number;   // InstanceLimitsID
  serviceType: string;
  servicePort: number;
  sourceRanges: string[];
  projectId?: string;
  health?: string;
  dockerFile: string;
  cronSchedule?: string;
  maxConnections?: number;
  autoScaling?: boolean;
  autoDeploy?: boolean;
  prPreviews?: boolean;
  notifications?: boolean;
}

export type RepositoryInspectionResponse = {
  containerType: string;
  buildCmd: string;
  runCmd: string;
  servicePort: number;
  dockerFile: string;
  branch: string;
  files: string[];
  envs?: EnvironmentVariable[];
}

export type ServiceListItemDTO = {
  id: number;               // uint -> number
  name: string;
  status: string;
  updated: string;          
  container_type: string;
  limit_cpu: string;
  limit_memory: string;
  request_cpu: string;
  request_memory: string;
};


export type ServiceHeaderDTO ={
  id?: number;
  name: string;
  repo?: string;
  branch?: string;
  type?: string;
  isPublic?: string;
  public_url?: string;
  private_url?: string;
  deployment_name?: string;
  version?: number;
  service_status?: string;
  secondary_status?: string;
  containertype?: string;
  limit_cpu?: string;
  limit_memory?: string;
  request_cpu?: string;
  request_memory?: string;
  max_connections?: number;

}

export type DeploymentEvent = {
  id: number;
  status: string;
  title: string;
  message: string;
  time: string;
  rollback: boolean;
  commit?: string;
  shortCommit?: string;
};

export type ServiceUpdateRequest = {
  name: string;
  gitRepo: string;
  gitBranch: string;
  buildCmd: string;
  runCmd: string;
  gitCreds: number;
  containerType: string;
  servicePort: number | string;
  instanceRequests: number;
  instanceLimits: number;
  serviceType: string;
  health: string;
  sourceRanges: string[];
  dockerFile: string;
  maxConnections?: number;
  autoScaling: boolean;
  autoDeploy: boolean;
  prPreviews: boolean;
  notifications: boolean;
  cronSchedule?: string;
};


export type LogMessage = {
  pod: string
  container?: string
  message: string
  time?: string
}
