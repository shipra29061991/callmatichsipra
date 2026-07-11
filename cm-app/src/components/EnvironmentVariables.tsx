
import { Trash2, Plus } from "lucide-react";
import type { createprops, EnvironmentVariable } from "../models/envtypes";
import { useState } from "react";
import EnvFileModal from "./EnvironmentFromFile";

export default function EnvironmentVariables({envs, setenvs, edit}: createprops) {

  const [fromFile, setFromFile] = useState<boolean>(false)


  const setKey = (val: string, index: number)=>{

    const envsCopy = [...envs];
    envsCopy[index] = {...envsCopy[index],
                        key: val
                      }
    setenvs(envsCopy)

  }

  const setValue = (val: string, index: number)=>{
    const envsCopy = [...envs];
    envsCopy[index] = {...envsCopy[index],
                       value: val
                      }
    setenvs(envsCopy)

  }

  const addEnv = ()=>{
    const envsCopy = [...envs];
    envsCopy.push({
        "key": "",
        "value": "",
        is_secret: false
    })
    setenvs(envsCopy)
  }

  const deleteEnv = (index: number)=>{
    const envsCopy = [...envs];
    envsCopy.splice(index,1)
    setenvs(envsCopy)
  }
  
  function addUnique(
    target: EnvironmentVariable[],
    source: EnvironmentVariable[]
  ) {

    const existingKeys = new Set<string>(target.map(item => item.key))
    for (const item of source) {
      if (!existingKeys.has(item.key)) {
        target.push(item)
        existingKeys.add(item.key)
      }
    }
    setFromFile(false)
    setenvs(envs)
  }


  return (
    <div className="border rounded-md p-6 bg-white">
      {/* Header */}
      <h2 className="text-lg font-semibold mb-1">Environment Variables</h2>
      <p className="text-sm text-gray-600 mb-6">
        Set environment-specific config and secrets (such as API keys), then
        read those values from your code.{" "}
        <span className="text-purple-600 cursor-pointer hover:underline">
          Learn more.
        </span>
      </p>

      {/* Inputs */}
      {envs.map((env, index)=>{
        return (
            <div className="flex items-center  gap-4 mb-3">
                {/* Name */}
                <div className="flex-1">
                <input
                    disabled={!edit}
                    value={env.key}
                    onChange={(e) => setKey(e.target.value, index)}
                    placeholder="NAME_OF_VARIABLE"
                    className={`w-full px-3 py-2 rounded-md border text-sm focus:outline-none focus:ring-2 border-gray-300 focus:ring-purple-300 disabled:bg-gray-50`}
                />
                </div>

                {/* Value */}
                <div className="flex-1">
                <input
                    disabled={!edit}
                    value={env.value}
                    onChange={(e) => setValue(e.target.value, index)}
                    placeholder="value"
                    className="w-full px-3 py-2 rounded-md border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-purple-300 disabled:bg-gray-50"
                />

                {/* Generate */}
                {/* <button
                    type="button"
                    className="absolute right-10 top-1/2 -translate-y-1/2 text-purple-600 text-sm flex items-center gap-1 hover:underline"
                >
                    <Wand2 size={14} />
                    Generate
                </button> */}

                {/* Delete */}
                </div>
                <div>
                    <button
                      disabled={!edit}
                      onClick={()=>{deleteEnv(index)}}
                      type="button"
                      className="text-gray-400 hover:text-red-500 disabled:bg-gray-50"
                    >
                        <Trash2 size={16} />
                    </button>
                </div>
            </div>
        )
      })

      }
      

      {/* Actions */}
      <div className="flex gap-3 mt-6">
        <button onClick={addEnv} disabled={!edit} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer disabled:bg-gray-50">
          <Plus size={14} />
          Add Environment Variable
        </button>
        {fromFile==false&&
          <button onClick={()=>{setFromFile(true)}} disabled={!edit} className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50 cursor-pointer disabled:bg-gray-50">
            <Plus size={14} />
            From .env file
          </button>
        }

        

        {/* <button className="flex items-center gap-2 px-3 py-2 border rounded-md text-sm hover:bg-gray-50">
          <FileText size={14} />
          Add from .env
        </button> */}
      </div>
      <EnvFileModal
        isOpen={fromFile}
        onClose={()=>{setFromFile(false)}}
        onParsed={(fileenvs)=>{addUnique(envs, fileenvs)}}
      >
      </EnvFileModal>
    </div>
  );
}
