type InstanceType = {
  ID: number;
  CPU: string;
  RAM: string;
  Order: number;
};

type Props = {
  instances: InstanceType[];
  value?: number;
  onChange: (id: number) => void;
  edit: boolean;
};

export default function InstanceTypeOptions({
  instances,
  value,
  onChange,
  edit
}: Props) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      {instances
        .sort((a, b) => a.Order - b.Order)
        .map(instance => {
          const selected = value === instance.ID;

          return (
            <button
              key={instance.ID}
              type="button"
              disabled={!edit}
              onClick={() => onChange(instance.ID)}
              className={`
                relative rounded-lg border p-4 text-left transition
                ${
                  selected
                    ? "border-purple-600 ring-2 ring-purple-500/30 bg-purple-50"
                    : "border-gray-200 hover:border-gray-300 hover:bg-gray-50"
                }
              `}
            >
              {/* Selection Indicator */}
              <div
                className={`
                  absolute top-3 right-3 h-4 w-4 rounded-full border
                  ${selected ? "border-purple-600 bg-purple-600" : "border-gray-300"}
                `}
              />

              <div className="space-y-1">
                <div className="text-sm font-medium text-gray-900">
                  {instance.CPU} CPU
                </div>
                <div className="text-xs text-gray-500">
                  {instance.RAM} RAM
                </div>
              </div>
            </button>
          );
        })}
    </div>
  );
}