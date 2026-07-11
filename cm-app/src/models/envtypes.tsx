

export type createprops = {

    envs: EnvironmentVariable[]
    setenvs: (envs: EnvironmentVariable[]) => void
    edit: boolean|undefined


}

export type envgroupProps = {

    name: string
    setName: (name: string) => void

}

export type EnvironmentVariable = {
  id?: number;
  key: string;
  value: string;
  is_secret?: boolean;
}

export type Environment = {
  id: number;
  name: string;
  variables?: EnvironmentVariable[];
  createdAt?: string;
  updatedAt?: string;
}


export type EnvironmentVarCount = {

  id?: number;
  name?: string;
  updatedAt?: string;
  variable_count?: number;


}

export type EnvironmentGroupProps = {
  scope?: string;
  projectId?: string|undefined;
}



export type SecretFile = {
  filename?: string;
  content?: string;
}