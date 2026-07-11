import { ChevronDown, Copy } from "lucide-react";

type Props = {
  name: string;
  envGroupId: string;
};

export default function EnvironmentGroupDetailHeader({
  name,
  envGroupId,
}: Props) {
  const copyToClipboard = () => {
    navigator.clipboard.writeText(envGroupId);
  };

  return (
    <div className="bg-white border-b border-gray-200 px-8 py-6">
      <div className="flex items-start justify-between">
        {/* Left section */}
        <div>
          {/* Breadcrumb / label */}
          <div className="flex items-center gap-2 text-xs uppercase tracking-wide text-gray-500">
            <span className="inline-block w-4 h-4 rounded bg-gray-100" />
            Environment Group
          </div>

          {/* Title */}
          <h1 className="mt-2 text-2xl font-semibold text-gray-900">
            {name}
          </h1>

          {/* Env Group ID */}
          <div className="mt-2 flex items-center gap-2 text-sm text-gray-600">
            <span>Env Group ID:</span>
            <span className="font-mono text-gray-900">{envGroupId}</span>
            <button
              onClick={copyToClipboard}
              className="text-blue-600 hover:text-blue-700"
              title="Copy ID"
            >
              <Copy size={14} />
            </button>
          </div>
        </div>

        {/* Right section */}
        <div>
          <button
            className="
              inline-flex items-center gap-2
              rounded-md border border-gray-300
              bg-white px-4 py-2
              text-sm font-medium text-gray-900
              hover:bg-gray-50
            "
          >
            Manage
            <ChevronDown size={16} />
          </button>
        </div>
      </div>
    </div>
  );
}
