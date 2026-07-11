export type OutputEndpointField = {
  key: string;
  label: string;
  type: "string" | "number" | "boolean" | "list" | "object";
  defaultValue?: any;
};

export type OutputEndpointPlugin = {
  plugin: string;
  displayName: string;
  fields: OutputEndpointField[];
  prefill: Record<string, any>;
};

export type OutputEndpoint = {
  id: number;
  name: string;
  plugin: string;
  enabled: boolean;
  config?: Record<string, any>;
  createdAt: string;
  updatedAt: string;
};

export type OutputEndpointRequest = {
  name: string;
  plugin: string;
  enabled?: boolean;
  config?: Record<string, any>;
};
