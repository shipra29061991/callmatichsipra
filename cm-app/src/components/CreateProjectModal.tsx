import { useState } from "react";
import Loader from "./Loader";
import { createProject } from "../lib/projects";

type CreateProjectModalProps = {
  open: boolean;
  onClose: () => void;
};

export default function CreateProjectModal({
  open,
  onClose,
}: CreateProjectModalProps) {


  const [loading, setLoading] = useState(false);
  

  const [projectName, setProjectName] = useState("");

  if (!open) return null;

  const isValid = projectName.trim().length > 0 ;


  const handleSubmit = () => {
    if (!isValid) return;
    setLoading(true);
    createProject({name: projectName}).then((res)=>{
      onClose()
    }).finally(()=>{
      setLoading(false)
    })


  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center">
      {/* Backdrop */}
      <div
        className="absolute inset-0 bg-black/30"
        onClick={onClose}
      />

      {/* Modal */}
      <div className="relative w-full max-w-md rounded-lg bg-white shadow-xl">
        {/* Header */}
        <div className="flex items-start justify-between px-6 py-4 border-b">
          <div>
            <h2 className="text-xl font-semibold text-gray-900">
              Create a project
            </h2>
            <p className="mt-1 text-sm text-gray-500">
              <span className="text-blue-600">Projects</span> organize your
              services to make app development easier.
            </p>
          </div>

          <button
            onClick={onClose}
            className="text-gray-400 hover:text-gray-600"
          >
            ✕
          </button>
        </div>

        {loading?
          <Loader>

          </Loader>:
          <>
            {/* Body */}
            <div className="px-6 py-4 space-y-4">
              {/* Project Name */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Project name
                </label>
                <input
                  type="text"
                  value={projectName}
                  onChange={(e) => setProjectName(e.target.value)}
                  className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm
                    focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                  autoFocus
                />
              </div>

              {/* Environment Select */}
              {/* <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Environment
                </label>
                <p className="mb-1 text-xs text-gray-500">
                  Set up an initial environment. You can add more later.
                </p>

                <select
                  value={environmentId}
                  onChange={(e) => setEnvironmentId(Number(e.target.value))}
                  className="w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm
                    focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
                >
                  <option value="" disabled>
                    Select environment
                  </option>
                  {environments.map((env) => (
                    <option key={env.id} value={env.id}>
                      {env.name}
                    </option>
                  ))}
                </select>
              </div> */}
            </div>  
          </>
        }

        {/* Footer */}
        <div className="flex items-center justify-end gap-3 px-6 py-4 border-t">
          <button
            onClick={onClose}
            className="rounded-md border border-gray-300 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
          >
            Cancel
          </button>

          <button
            disabled={!isValid}
            onClick={handleSubmit}
            className={`rounded-md px-4 py-2 text-sm text-white transition
              ${
                !isValid
                  ? "bg-gray-300 cursor-not-allowed"
                  : "bg-blue-600 hover:bg-blue-700"
              }`}
          >
            {"Create a project"}
          </button>
        </div>
        
      </div>
    </div>
  );
}
