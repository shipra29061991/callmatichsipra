import { useState } from "react";
import type { EnvironmentVariable } from "../models/envtypes";

export default function EnvFileModal({ isOpen, onClose, onParsed }:{isOpen: boolean, onClose: ()=>void, onParsed: (data:EnvironmentVariable[])=>void}) {
  const [file, setFile] = useState<File>();
  const [error, setError] = useState("");

  if (!isOpen) return null;

  function parseEnv(envText: string) {
        const result: EnvironmentVariable[] = [];

        envText.split(/\r?\n/).forEach(line => {
            line = line.trim();
            if (!line || line.startsWith('#')) return;

            const idx = line.indexOf('=');
            if (idx === -1) return;

            const key = line.slice(0, idx).trim();
            let value = line.slice(idx + 1).trim();

            if (
            (value.startsWith('"') && value.endsWith('"')) ||
            (value.startsWith("'") && value.endsWith("'"))
            ) {
            value = value.slice(1, -1);
            }

            result.push({
                key: key,
                value: value
            })
        });

        return result;
  }



  const handleParse = async () => {
    if (!file) {
      setError("Please select a .env file");
      return;
    }

    try {
      const text = await file.text();
      const parsed = parseEnv(text);
      onParsed?.(parsed);
      onClose();
    } catch {
      setError("Failed to read file");
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">
      <div className="w-full max-w-md rounded-lg bg-white p-6 shadow-xl">
        <h2 className="text-lg font-semibold text-gray-900">
          Upload Env File
        </h2>

        <div className="mt-4">
          <input
            type="file"
            accept=".env"
            className="block w-full text-sm text-gray-700
              file:mr-4 file:rounded-md file:border-0
              file:bg-gray-100 file:px-4 file:py-2
              file:text-sm file:font-medium
              hover:file:bg-gray-200"
            onChange={(e) => {
              setFile(e.target.files[0]);
              setError("");
            }}
          />
        </div>

        {error && (
          <p className="mt-2 text-sm text-red-600">{error}</p>
        )}

        <div className="mt-6 flex justify-end gap-3">
          <button
            onClick={onClose}
            className="rounded-md border border-gray-300 px-4 py-2 text-sm
              text-gray-700 hover:bg-gray-100"
          >
            Cancel
          </button>

          <button
            onClick={handleParse}
            className="rounded-md bg-blue-600 px-4 py-2 text-sm
              font-medium text-white hover:bg-blue-700"
          >
            Parse Env File
          </button>
        </div>
      </div>
    </div>
  );
}
