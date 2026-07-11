import type { envgroupProps } from "../models/envtypes";

export default function EnvironmentCreationHeader({name, setName}: envgroupProps) {
  return (
    <div className="bg-white border border-gray-200 rounded-lg p-6">
      {/* Title */}
      <h1 className="text-2xl font-semibold text-gray-900 mb-6">
        New Environment Group
      </h1>

      {/* Form Row */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 items-start">
        {/* Left label section */}
        <div>
          <label className="block text-sm font-medium text-gray-900">
            Group Name
          </label>
          <p className="text-sm text-gray-500 mt-1">
            A unique name for your environment group.
          </p>
        </div>

        {/* Right input */}
        <div className="md:col-span-2">
          <input
            value={name}
            onChange={(e)=>{setName(e.target.value)}}
            type="text"
            placeholder=""
            className="
              w-full
              rounded-md
              border border-gray-300
              px-3 py-2
              text-sm
              focus:outline-none
              focus:ring-2
              focus:ring-blue-500
              focus:border-blue-500
            "
          />
        </div>
      </div>
    </div>
  );
}
