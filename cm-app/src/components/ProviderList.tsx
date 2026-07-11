import { useEffect, useRef, useState } from "react";
import { listProviders, setProviderDefault, deleteProvider } from "../lib/settings";
import { useNavigate } from "react-router-dom";
import { CheckCircle, Circle, Edit, Trash2, Plus, Github, GitBranch, Key } from "lucide-react";
import { useAuth } from "../auth/AuthProvider";
import { PUBLIC_API_BASE } from "../lib/constants";

interface Provider {
  id: number;
  name: string;
  installationId: number;
  appSlug: string | null;
  default: boolean;
  username?: string;
}

export default function ProviderList() {
  const [providers, setProviders] = useState<Provider[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [dropdownOpen, setDropdownOpen] = useState(false);
  const navigate = useNavigate();
  const dropdownRef = useRef<HTMLDivElement>(null);
  const {token} = useAuth()

  // Close dropdown on outside click
  useEffect(() => {
    const handler = (e: any) => {
      if (dropdownRef.current && !dropdownRef.current.contains(e.target)) {
        setDropdownOpen(false);
      }
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  const handleAddProvider = (providerType: string) => {
    setDropdownOpen(false);
    const fromurl = encodeURIComponent(window.location.href);
    switch (providerType) {
      case "ssh":
        navigate("/private-key/");
        break;
      case "github":
        window.location.href = `${PUBLIC_API_BASE}/github/redirect?token=${token}&fromurl=${fromurl}`;
        break;
      case "gitlab":
        window.location.href = `${PUBLIC_API_BASE}/gitlab/redirect?token=${token}&fromurl=${fromurl}`;
        break;
      case "bitbucket":
        window.location.href = `${PUBLIC_API_BASE}/bitbucket/redirect?token=${token}&fromurl=${fromurl}`;
        break;
    }
  };

  const fetchProviders = async () => {
    try {
      setLoading(true);
      const res = await listProviders();

      setProviders(res);
    } catch (err: any) {
      setError(err.message ?? "Something went wrong");
    } finally {
      setLoading(false);
    }
  };

  const handleSetDefault = async (providerId: number) => {
    try {
      await setProviderDefault(providerId);
      // Refresh the list to show updated default status
      await fetchProviders();
    } catch (err: any) {
      setError(err.message ?? "Failed to set provider as default");
    }
  };

  const handleDelete = async (providerId: number) => {
    if (!confirm("Are you sure you want to delete this provider?")) {
      return;
    }

    try {
      await deleteProvider(providerId);
      // Refresh the list
      await fetchProviders();
    } catch (err: any) {
      setError(err.message ?? "Failed to delete provider");
    }
  };

  const handleEdit = (providerId: number) => {
    navigate(`/private-key/${providerId}`);
  };

  useEffect(() => {
    fetchProviders();
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center py-6">
        <span className="text-sm text-gray-500">Loading providers...</span>
      </div>
    );
  }

  if (error) {
    return (
      <div className="py-4 text-sm text-red-600">
        {error}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-end">
        <div className="relative inline-block" ref={dropdownRef}>
          {/* Button */}
          <button
            onClick={() => setDropdownOpen(!dropdownOpen)}
            className="flex items-center gap-2 bg-gray-900 text-white px-4 py-2 rounded-md hover:bg-gray-800 transition"
          >
            <Plus size={16} />
            Add Provider
          </button>

          {/* Dropdown */}
          {dropdownOpen && (
            <div className="absolute right-0 mt-2 w-56 bg-white rounded-md shadow-lg border z-50">
              <button
                onClick={() => handleAddProvider("ssh")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <Key size={16} />
                SSH Key
              </button>
              <button
                onClick={() => handleAddProvider("github")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <Github size={16} />
                GitHub
              </button>
              <button
                onClick={() => handleAddProvider("gitlab")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <GitBranch size={16} />
                GitLab
              </button>
              <button
                onClick={() => handleAddProvider("bitbucket")}
                className="w-full flex items-center gap-3 px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
              >
                <GitBranch size={16} />
                Bitbucket
              </button>
            </div>
          )}
        </div>
      </div>
      {providers.length === 0 ? (
        <div className="rounded-lg border border-dashed border-gray-300 bg-gray-50 py-8 text-center text-sm text-gray-500">
          No providers found
        </div>
      ) : (
        <div className="rounded-lg border border-gray-200 bg-white overflow-hidden">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Type
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Name
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Default
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {providers.map((provider) => (
                <tr key={provider.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                    {provider.name}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {provider.name === "SSH" ? 
                      (provider.username ? provider.username : `ID: ${provider.installationId}`) :
                      provider.username? provider.username : 
                      `ID: ${provider.installationId}`}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    {provider.default ? (
                      <div className="flex items-center text-green-600">
                        <CheckCircle className="h-4 w-4 mr-2" />
                        <span className="text-sm">Default</span>
                      </div>
                    ) : (
                      <button
                        onClick={() => handleSetDefault(provider.id)}
                        className="flex items-center text-gray-500 hover:text-green-600"
                      >
                        <Circle className="h-4 w-4 mr-2" />
                        <span className="text-sm">Set Default</span>
                      </button>
                    )}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm font-medium">
                    <div className="flex items-center space-x-2">
                      {provider.name === "SSH" && (
                        <button
                          onClick={() => handleEdit(provider.installationId)}
                          className="text-indigo-600 hover:text-indigo-900"
                          title="Edit"
                        >
                          <Edit className="h-4 w-4" />
                        </button>
                      )}
                      <button
                        onClick={() => handleDelete(provider.id)}
                        className="text-red-600 hover:text-red-900"
                        title="Delete"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}