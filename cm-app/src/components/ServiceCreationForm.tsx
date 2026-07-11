import { useEffect, useMemo, useState } from "react";
import type { Dispatch, SetStateAction } from "react";
import { inspectProviderRepository, listInstanceTypes, listProviderRepositories, listProviders } from "../lib/settings";
import InstanceTypeOptions from "./InstanceTypes";
import { Plus, Trash2 } from "lucide-react";
import { useToast } from "./toast/ToastContext";
import { useNavigate } from "react-router-dom";
import type { RepositoryInspectionResponse } from "../models/services";
import { generateServiceNameFromRepo } from "../lib/services";

type Provider = {
  id: number;
  name: string;
  installationId: number;
  appSlug: string | null;
  default: boolean;
  username?: string;
}

type RepositoryOption = {
  value: string;
  label: string;
}

export default function ServiceDetailsForm({
  serviceobj,
  setServiceObj,
  setEnvObjs,
  edit,
  incrementLoading,
  decrementLoading
}:{serviceobj: any, setServiceObj: any, setEnvObjs?: Dispatch<SetStateAction<any[]>>, edit: any, incrementLoading: ()=>void, decrementLoading: ()=>void}) {
  const [providers, setProviders] = useState<Provider[]>([]);
  const [repoOptions, setRepoOptions] = useState<RepositoryOption[]>([]);
  const [repoLoading, setRepoLoading] = useState(false);
  const [repoInspecting, setRepoInspecting] = useState(false);
  const [repoAutofillComplete, setRepoAutofillComplete] = useState(false);
  const [repoQuery, setRepoQuery] = useState("");
  const [repoDropdownOpen, setRepoDropdownOpen] = useState(false);
  const [instanceTypes, setInstanceTypes] = useState([]);

  const {showToast} = useToast();
  const navigate = useNavigate();

  const selectedProvider = providers.find((provider) => String(provider.id) === String(serviceobj.gitCreds));
  const selectedProviderKind = (selectedProvider?.name ?? "").toLowerCase();
  const isSelectableRepoProvider = selectedProviderKind === "github" || selectedProviderKind === "gitlab" || selectedProviderKind === "bitbucket";
  const hasSelectedRepo = typeof serviceobj.gitRepo === "string" && serviceobj.gitRepo.trim().length > 0;
  const autofillReady = hasSelectedRepo && repoAutofillComplete;
  const filteredRepoOptions = useMemo(() => {
    const query = repoQuery.trim().toLowerCase();
    if (!query) {
      return repoOptions;
    }

    return repoOptions.filter((repo) =>
      repo.label.toLowerCase().includes(query) || repo.value.toLowerCase().includes(query)
    );
  }, [repoOptions, repoQuery]);

  const updateServiceObj = (patch: Record<string, any>) => {
    setServiceObj({...serviceobj, ...patch});
  };

  const setHealth = (val: any)=>{
    updateServiceObj({health: val});
  };

  const setSourceRanges = (val: any)=>{
    updateServiceObj({sourceRanges: val});
  };

  const setServicePort = (val: any)=>{
    if(val==""){
      updateServiceObj({servicePort: val});
      return;
    }

    val = parseInt(val);
    if(Number.isNaN(val)){
      showToast("Service port can only be integer", "error");
      return;
    }

    updateServiceObj({servicePort: val});
  };

  const setInstanceRequests = (val: any)=>{
    updateServiceObj({instanceRequests: val});
  };

  const setRunCmd = (val: any)=>{
    updateServiceObj({runCmd: val});
  };

  const setBuildCmd = (val: any)=>{
    updateServiceObj({buildCmd: val});
  };

  const setContainerType = (val: any)=>{
    updateServiceObj({containerType: val});
  };

  const setGitBranch = (val: any)=>{
    updateServiceObj({gitBranch: val});
  };

  const setGitRepo = (val: any)=>{
    setRepoAutofillComplete(false);
    updateServiceObj({gitRepo: val});
  };

  const setName = (val: any)=>{
    updateServiceObj({name: val});
  };

  const setGitCreds = (val: any)=>{
    setRepoAutofillComplete(false);
    updateServiceObj({gitCreds: val, gitRepo: ""});
    setRepoQuery("");
    setRepoDropdownOpen(false);
  };

  const setSourceRange = (val: any, index: any)=>{
    const sourceRangesCopy = [...serviceobj.sourceRanges];
    sourceRangesCopy[index] = val;
    setSourceRanges(sourceRangesCopy);
  };

  const deleteSourceRange = (index: number)=>{
    const sourceRangesCopy = [...serviceobj.sourceRanges];
    sourceRangesCopy.splice(index,1);
    setSourceRanges(sourceRangesCopy);
  };

  const addSourceRange = ()=>{
    const sourceRangesCopy = [...serviceobj.sourceRanges];
    sourceRangesCopy.push("");
    setSourceRanges(sourceRangesCopy);
  };

  const setDockerFile = (val: string)=>{
    updateServiceObj({dockerFile: val});
  };

  useEffect(()=>{
    incrementLoading();
    listProviders().then((res: Provider[])=>{
      setProviders(res);

      const defaultProvider = res.find((provider) => provider.default) ?? res[0];
      if (defaultProvider && !serviceobj.gitCreds) {
        updateServiceObj({gitCreds: String(defaultProvider.id)});
      }
    }).finally(()=>{
      decrementLoading();
    });
  },[]);

  useEffect(()=>{
    incrementLoading();
    listInstanceTypes().then((res)=>{
      setInstanceTypes(res.data);
      const lowestInstance = [...res.data].sort((a, b) => a.Order - b.Order)[0];
      if (lowestInstance && !serviceobj.instanceRequests) {
        updateServiceObj({
          instanceRequests: lowestInstance.ID,
          instanceLimits: lowestInstance.ID,
        });
      }
    }).finally(()=>{
      decrementLoading();
    });
  },[]);

  useEffect(() => {
    if (!selectedProvider || !isSelectableRepoProvider) {
      setRepoOptions([]);
      setRepoLoading(false);
      setRepoAutofillComplete(false);
      setRepoQuery(serviceobj.gitRepo ?? "");
      setRepoDropdownOpen(false);
      return;
    }

    setRepoLoading(true);
    setRepoAutofillComplete(false);
    listProviderRepositories(selectedProvider.id).then((repos: RepositoryOption[]) => {
      setRepoOptions(repos);
    }).catch((err: any) => {
      setRepoOptions([]);
      showToast(err.message ?? "Failed to load repositories", "error");
    }).finally(() => {
      setRepoLoading(false);
    });
  }, [selectedProvider?.id, isSelectableRepoProvider]);

  useEffect(() => {
    setRepoQuery(serviceobj.gitRepo ?? "");
  }, [serviceobj.gitRepo]);

  useEffect(() => {
    if (!serviceobj.gitRepo || repoDropdownOpen || serviceobj.name?.trim()) {
      return;
    }

    updateServiceObj({
      name: generateServiceNameFromRepo(serviceobj.gitRepo),
    });
  }, [serviceobj.gitRepo, repoDropdownOpen, serviceobj.name]);

  useEffect(() => {
    if (!selectedProvider || !serviceobj.gitRepo || repoDropdownOpen) {
      return;
    }

    incrementLoading();
    setRepoInspecting(true);
    let inspectionSucceeded = false;
    inspectProviderRepository(selectedProvider.id, serviceobj.gitRepo, serviceobj.gitBranch).then((result: RepositoryInspectionResponse) => {
      inspectionSucceeded = true;
      updateServiceObj({
        containerType: result.containerType || serviceobj.containerType,
        buildCmd: result.buildCmd ?? "",
        runCmd: result.runCmd ?? "",
        servicePort: result.servicePort || serviceobj.servicePort,
        dockerFile: result.dockerFile ?? "",
        gitBranch: serviceobj.gitBranch || result.branch || "main",
      });

      if (setEnvObjs && result.envs?.length) {
        setEnvObjs((current: any[]) => {
          const envMap = new Map<string, any>();
          for (const item of current ?? []) {
            if (item?.key) {
              envMap.set(item.key, item);
            }
          }

          for (const item of result.envs ?? []) {
            if (item?.key && !envMap.has(item.key)) {
              envMap.set(item.key, {
                key: item.key,
                value: item.value ?? "",
                is_secret: item.is_secret ?? false,
              });
            }
          }

          return Array.from(envMap.values());
        });
      }
    }).catch((err: any) => {
      showToast(err.message ?? "Failed to inspect repository", "error");
    }).finally(() => {
      setRepoInspecting(false);
      setRepoAutofillComplete(inspectionSucceeded);
      decrementLoading();
    });
  }, [selectedProvider?.id, serviceobj.gitRepo, repoDropdownOpen]);

  return (
    <div>
      <div className="bg-white p-6 space-y-6">
        <FormRow
          label="Git Credentials"
          optional={false}
          description="Select the source provider for this service."
        >
          <div className="flex gap-3">
            <select
              className="flex-1 px-3 py-2 border rounded-md text-sm text-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-300"
              value={serviceobj.gitCreds}
              disabled={!edit}
              onChange={(e)=>{setGitCreds(e.target.value);}}
            >
              <option value="" disabled>
                Select an option
              </option>

              {providers.map((provider) => (
                <option key={provider.id} value={provider.id}>
                  {provider.name === "SSH" ? `SSH${provider.username ? ` - ${provider.username}` : ""}` :`${provider.name}-${provider.username}` }
                  {provider.default ? " (Default)" : ""}
                </option>
              ))}
            </select>

            <button
              type="button"
              onClick={() => navigate("/settings")}
              className="shrink-0 px-4 py-2 border rounded-md text-sm hover:bg-gray-50"
            >
              Add Provider
            </button>
          </div>
        </FormRow>

        <FormRow
          label="Repository"
          optional={false}
          description="The Git repository to build and deploy."
        >
          {isSelectableRepoProvider ? (
            <div className="relative">
              <input
                type="text"
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                value={repoQuery}
                placeholder={repoLoading ? "Loading repositories..." : repoInspecting ? "Inspecting repository..." : "Search and select a repository"}
                disabled={!edit || repoLoading || repoInspecting || !selectedProvider}
                onFocus={() => setRepoDropdownOpen(true)}
                onBlur={() => {
                  window.setTimeout(() => {
                    setRepoDropdownOpen(false);
                    setRepoQuery(serviceobj.gitRepo ?? "");
                  }, 150);
                }}
                onChange={(e)=>{
                  const value = e.target.value;
                  setRepoQuery(value);
                  setRepoDropdownOpen(true);
                  if (!value) {
                    setGitRepo("");
                  }
                }}
              />
              {repoDropdownOpen && !repoLoading && filteredRepoOptions.length > 0 && (
                <div className="absolute z-20 mt-1 max-h-64 w-full overflow-y-auto rounded-md border bg-white shadow-lg">
                  {filteredRepoOptions.map((repo) => (
                    <button
                      key={repo.value}
                      type="button"
                      className="block w-full px-3 py-2 text-left text-sm hover:bg-gray-50"
                      onMouseDown={(e) => e.preventDefault()}
                      onClick={() => {
                        setGitRepo(repo.value);
                        setRepoQuery(repo.label);
                        setRepoDropdownOpen(false);
                      }}
                    >
                      {repo.label}
                    </button>
                  ))}
                </div>
              )}
              {repoDropdownOpen && !repoLoading && filteredRepoOptions.length === 0 && repoQuery.trim() !== "" && (
                <div className="absolute z-20 mt-1 w-full rounded-md border bg-white px-3 py-2 text-sm text-gray-500 shadow-lg">
                  No repositories found
                </div>
              )}
            </div>
          ) : (
            <input
              type="text"
              defaultValue=""
              value={serviceobj.gitRepo}
              disabled={!edit || !selectedProvider}
              onChange={(e)=>{setGitRepo(e.target.value);}}
              className="w-full px-3 py-2 border rounded-md text-sm text-gray-500 focus:outline-none focus:ring-2 focus:ring-purple-300"
            />
          )}
        </FormRow>

        {autofillReady ? (
          <>
            <FormRow
              label="Name"
              optional={false}
              description="A unique name for your web service."
            >
              <input
                type="text"
                disabled={!edit}
                defaultValue="Name of the service"
                value={serviceobj.name}
                onChange={(e)=>{setName(e.target.value);}}
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
              />
            </FormRow>

            <FormRow
              label="Branch"
              optional={false}
              description="The Git branch to build and deploy."
            >
              <input
                type="text"
                defaultValue="main"
                value={serviceobj.gitBranch}
                disabled={!edit}
                onChange={(e)=>{setGitBranch(e.target.value);}}
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
              />
            </FormRow>

            <FormRow
              label="Container Runtime"
              optional={false}
              description="Choose the runtime environment for this service."
            >
              <select
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                value={serviceobj.containerType}
                disabled={!edit}
                onChange={(e)=>{setContainerType(e.target.value);}}
              >
                <option value="" disabled>
                  Select an option
                </option>
                <option value="docker">Docker</option>
                <option value="javascript">Node.js</option>
                <option value="go">Go</option>
                <option value="python">Python</option>
              </select>
            </FormRow>

            <FormRow
              label="Server requests"
              optional={false}
              description="Select the instance for server requests"
            >
              <InstanceTypeOptions
                instances={instanceTypes}
                value={serviceobj.instanceRequests}
                onChange={setInstanceRequests}
                edit={edit}
              />
            </FormRow>

            {serviceobj.containerType!="docker" ? (
              <>
                <FormRow
                  label="Build Cmd"
                  optional={false}
                  description="Command to build the dependencies of container"
                >
                  <input
                    type="text"
                    defaultValue="main"
                    value={serviceobj.buildCmd}
                    disabled={!edit}
                    onChange={(e)=>{setBuildCmd(e.target.value);}}
                    className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                  />
                </FormRow>
                <FormRow
                  label="Run Cmd"
                  optional={false}
                  description="Command to run application"
                >
                  <input
                    type="text"
                    defaultValue="main"
                    value={serviceobj.runCmd}
                    disabled={!edit}
                    onChange={(e)=>{setRunCmd(e.target.value);}}
                    className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                  />
                </FormRow>
              </>
            ) : (
              <FormRow
                label="Dockerfile"
                optional={false}
                description="path to dockerfile"
              >
                <input
                  type="text"
                  defaultValue="./Dockerfile"
                  value={serviceobj.dockerFile}
                  disabled={!edit}
                  onChange={(e)=>{setDockerFile(e.target.value);}}
                  className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                />
              </FormRow>
            )}

            <FormRow
              label="Service port"
              optional={false}
              description="Port on which the service runs"
            >
              <input
                type="text"
                defaultValue="80"
                value={serviceobj.servicePort}
                disabled={!edit}
                onChange={(e)=>{setServicePort(e.target.value);}}
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
              />
            </FormRow>

            {serviceobj.serviceType === "cronjob" && (
              <FormRow
                label="Cron schedule"
                optional={false}
                description="Cron expression used to run this job."
              >
                <input
                  type="text"
                  defaultValue="0 * * * *"
                  value={serviceobj.cronSchedule}
                  disabled={!edit}
                  onChange={(e)=>{updateServiceObj({cronSchedule: e.target.value});}}
                  className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
                />
              </FormRow>
            )}

            <FormRow
              label="Health endpoint"
              optional={false}
              description="Endpoint for health and liveniness probe"
            >
              <input
                type="text"
                defaultValue="80"
                value={serviceobj.health}
                disabled={!edit}
                onChange={(e)=>{setHealth(e.target.value);}}
                className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
              />
            </FormRow>

            <FormRow
              label="Access/Source Ranges"
              optional={false}
              description="Ip ranges to allow to access your service"
            >
              <>
                {serviceobj.sourceRanges.map((range: any, index: any)=>(
                  <div key={index} className="flex items-center gap-4 mb-3">
                    <div className="flex-1">
                      <input
                        value={range}
                        disabled={!edit}
                        onChange={(e) => setSourceRange(e.target.value, index)}
                        placeholder="IP or IP Range"
                        className="w-full px-3 py-2 rounded-md border text-sm focus:outline-none focus:ring-2 border-gray-300 focus:ring-purple-300"
                      />
                    </div>

                    <div>
                      <button
                        disabled={!edit}
                        onClick={()=>{deleteSourceRange(index);}}
                        type="button"
                        className="text-gray-400 hover:text-red-500"
                      >
                        <Trash2 size={16} />
                      </button>
                    </div>
                  </div>
                ))}
                <div className="flex gap-3 mt-6">
                  <button disabled={!edit} onClick={addSourceRange} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer">
                    <Plus size={14} />
                    Add Source Range
                  </button>
                </div>
              </>
            </FormRow>
          </>
        ) : (
          hasSelectedRepo && (
            <div className="rounded-md border border-dashed border-gray-300 bg-gray-50 px-4 py-3 text-sm text-gray-500">
              Inspecting the repository and preparing the service fields...
            </div>
          )
        )}
      </div>
    </div>
  );
}

function FormRow({ label, description, optional, children }:{label: any, description: any, optional: any, children: any}) {
  return (
    <div className="grid grid-cols-12 gap-6 items-start">
      <div className="col-span-4">
        <label className="font-medium text-sm">
          {label}{" "}
          {optional && (
            <span className="text-gray-400 font-normal">Optional</span>
          )}
        </label>
        <p className="text-sm text-gray-600 mt-1">{description}</p>
      </div>

      <div className="col-span-8">{children}</div>
    </div>
  );
}
