import { useEffect, useMemo, useState } from "react";
import type { FormEvent } from "react";
import { Mail, RefreshCw, Send, Shield, Users } from "lucide-react";
import FancyLoader from "../components/FancyLoader";
import { useToast } from "../components/toast/ToastContext";
import { inviteProjectUser, listProjectAccess, listProjects } from "../lib/projects";
import type { ProjectAccessDTO, ProjectPermission, ProjectResponseDTO } from "../models/projects";

const PERMISSIONS: { value: ProjectPermission; label: string; description: string }[] = [
  { value: "view", label: "View", description: "Can inspect project services and settings." },
  { value: "create", label: "Create", description: "Can create and update project resources." },
  { value: "deploy", label: "Deploy", description: "Can manage access and deploy changes." },
];

const permissionLabel = (permission: ProjectPermission) =>
  PERMISSIONS.find((item) => item.value === permission)?.label ?? permission;

type ProjectSelection = number | "all" | null;
type CompanyUserRow = ProjectAccessDTO & {
  projectId: number;
  projectName: string;
};

export default function CompanyUsersPage() {
  const { showToast } = useToast();
  const [projects, setProjects] = useState<ProjectResponseDTO[]>([]);
  const [selectedProjectId, setSelectedProjectId] = useState<ProjectSelection>(null);
  const [members, setMembers] = useState<CompanyUserRow[]>([]);
  const [email, setEmail] = useState("");
  const [permission, setPermission] = useState<ProjectPermission>("view");
  const [loadingProjects, setLoadingProjects] = useState(true);
  const [loadingMembers, setLoadingMembers] = useState(false);
  const [inviting, setInviting] = useState(false);

  const selectedProject = useMemo(
    () => projects.find((project) => project.id === selectedProjectId),
    [projects, selectedProjectId]
  );

  const allProjectsSelected = selectedProjectId === "all";
  const memberColumnCount = allProjectsSelected ? 3 : 2;
  const selectedProjectLabel = allProjectsSelected ? "All projects" : selectedProject?.name ?? "Project";

  const loadMembers = (selection: ProjectSelection) => {
    setLoadingMembers(true);

    if (selection === "all") {
      Promise.all(
        projects.map((project) =>
          listProjectAccess(project.id).then((res) =>
            res.map((member) => ({
              ...member,
              projectId: project.id,
              projectName: project.name,
            }))
          )
        )
      )
        .then((projectMembers) => setMembers(projectMembers.flat()))
        .finally(() => setLoadingMembers(false));
      return;
    }

    if (!selection) {
      setMembers([]);
      setLoadingMembers(false);
      return;
    }

    const project = projects.find((item) => item.id === selection);
    listProjectAccess(selection)
      .then((res) =>
        setMembers(
          res.map((member) => ({
            ...member,
            projectId: selection,
            projectName: project?.name ?? "Project",
          }))
        )
      )
      .finally(() => setLoadingMembers(false));
  };

  useEffect(() => {
    listProjects()
      .then((res) => {
        setProjects(res);
        if (res.length > 0) {
          setSelectedProjectId("all");
        }
      })
      .finally(() => setLoadingProjects(false));
  }, []);

  useEffect(() => {
    if (selectedProjectId && projects.length > 0) {
      loadMembers(selectedProjectId);
    } else {
      setMembers([]);
    }
  }, [selectedProjectId, projects]);

  const inviteUser = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();

    if (!selectedProjectId || inviting) {
      return;
    }

    setInviting(true);

    const targetProjects = selectedProjectId === "all" ? projects : projects.filter((project) => project.id === selectedProjectId);

    Promise.all(targetProjects.map((project) => inviteProjectUser(project.id, { email, permission })))
      .then(() => {
        showToast(selectedProjectId === "all" ? "Invites sent" : "Invite sent", "success");
        setEmail("");
        loadMembers(selectedProjectId);
      })
      .finally(() => setInviting(false));
  };

  if (loadingProjects) {
    return <FancyLoader text="Loading company users ..." />;
  }

  return (
    <div className="min-h-screen bg-gray-50 p-8">
      <div className="mx-auto max-w-6xl space-y-6">
        <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <div>
            <div className="flex items-center gap-3 text-gray-500">
              <Users size={18} />
              <span className="text-sm font-medium">User Settings</span>
            </div>
            <h1 className="mt-2 text-2xl font-semibold text-gray-950">Company Users</h1>
          </div>

          <label className="flex flex-col gap-1 text-sm text-gray-600">
            Project
            <select
              value={selectedProjectId ?? ""}
              onChange={(event) => {
                const value = event.target.value;
                setSelectedProjectId(value === "all" ? "all" : Number(value));
              }}
              className="min-w-64 rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-900 outline-none focus:border-purple-500"
              disabled={projects.length === 0}
            >
              <option value="all">All projects</option>
              {projects.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
          </label>
        </div>

        {projects.length === 0 ? (
          <div className="rounded-md border border-dashed border-gray-300 bg-white p-8 text-center">
            <h2 className="text-lg font-semibold text-gray-900">No projects yet</h2>
            <p className="mt-2 text-sm text-gray-500">Create a project before inviting company users.</p>
          </div>
        ) : (
          <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
            <section className="rounded-md border bg-white">
              <div className="flex items-center justify-between border-b px-5 py-4">
                <div>
                  <h2 className="text-base font-semibold text-gray-950">
                    {selectedProjectLabel} members
                  </h2>
                  <p className="mt-1 text-sm text-gray-500">{members.length} users with project access</p>
                </div>
                <button
                  type="button"
                  onClick={() => loadMembers(selectedProjectId)}
                  className="inline-flex h-9 w-9 items-center justify-center rounded-md border text-gray-600 hover:bg-gray-100"
                  disabled={!selectedProjectId || loadingMembers}
                  title="Refresh members"
                >
                  <RefreshCw size={16} className={loadingMembers ? "animate-spin" : ""} />
                </button>
              </div>

              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="bg-gray-50 text-xs uppercase text-gray-500">
                    <tr>
                      <th className="px-5 py-3 font-semibold">User</th>
                      {allProjectsSelected && <th className="px-5 py-3 font-semibold">Project</th>}
                      <th className="px-5 py-3 font-semibold">Permission</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y">
                    {loadingMembers ? (
                      <tr>
                        <td className="px-5 py-8 text-center text-gray-500" colSpan={memberColumnCount}>
                          Loading members ...
                        </td>
                      </tr>
                    ) : members.length === 0 ? (
                      <tr>
                        <td className="px-5 py-8 text-center text-gray-500" colSpan={memberColumnCount}>
                          No members found for this selection.
                        </td>
                      </tr>
                    ) : (
                      members.map((member) => (
                        <tr key={`${member.projectId}-${member.userId}-${member.email}`} className="hover:bg-gray-50">
                          <td className="px-5 py-4">
                            <div className="flex items-center gap-3">
                              <div className="flex h-9 w-9 items-center justify-center rounded-md bg-gray-900 text-sm font-semibold text-white">
                                {member.email.charAt(0).toUpperCase()}
                              </div>
                              <span className="font-medium text-gray-900">{member.email}</span>
                            </div>
                          </td>
                          {allProjectsSelected && (
                            <td className="px-5 py-4 text-gray-700">{member.projectName}</td>
                          )}
                          <td className="px-5 py-4">
                            <span className="inline-flex items-center gap-2 rounded-md bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-700">
                              <Shield size={14} />
                              {permissionLabel(member.permission)}
                            </span>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </section>

            <form onSubmit={inviteUser} className="rounded-md border bg-white p-5">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-md bg-purple-100 text-purple-700">
                  <Mail size={18} />
                </div>
                <div>
                  <h2 className="text-base font-semibold text-gray-950">Invite user</h2>
                  <p className="text-sm text-gray-500">
                    Send access to {allProjectsSelected ? "all projects" : "the selected project"}.
                  </p>
                </div>
              </div>

              <label className="mt-5 block text-sm font-medium text-gray-700">
                Email
                <input
                  type="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  required
                  className="mt-2 w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-purple-500"
                  placeholder="user@company.com"
                />
              </label>

              <div className="mt-5 space-y-2">
                <span className="text-sm font-medium text-gray-700">Permission</span>
                {PERMISSIONS.map((item) => (
                  <label
                    key={item.value}
                    className={`flex cursor-pointer gap-3 rounded-md border p-3 ${
                      permission === item.value ? "border-purple-500 bg-purple-50" : "border-gray-200"
                    }`}
                  >
                    <input
                      type="radio"
                      name="permission"
                      value={item.value}
                      checked={permission === item.value}
                      onChange={() => setPermission(item.value)}
                      className="mt-1"
                    />
                    <span>
                      <span className="block text-sm font-medium text-gray-900">{item.label}</span>
                      <span className="block text-xs text-gray-500">{item.description}</span>
                    </span>
                  </label>
                ))}
              </div>

              <button
                type="submit"
                disabled={!selectedProjectId || inviting}
                className="mt-6 inline-flex w-full items-center justify-center gap-2 rounded-md bg-black px-4 py-2 text-sm font-medium text-white hover:bg-gray-900 disabled:cursor-not-allowed disabled:bg-gray-400"
              >
                <Send size={16} />
                {inviting ? "Sending invite ..." : "Send invite"}
              </button>
            </form>
          </div>
        )}
      </div>
    </div>
  );
}
