import { Search, Plus } from "lucide-react";
import { useEffect, useState } from "react";
import { NavLink } from "react-router-dom";
import FancyLoader from "../components/FancyLoader";
import type { EnvironmentGroupProps, EnvironmentVarCount } from "../models/envtypes";
import { getYearsAndMonthsDiff } from "../utils";
import { listEnvWithVarCount } from "../lib/envrionmentvar";

export default function EnvironmentGroupsPage({
    scope,
    projectId
}: EnvironmentGroupProps) {
  
    const [loading, setLoading] = useState(true)
    const [envs, setEnvs] = useState<EnvironmentVarCount[]>([])


    useEffect(()=>{
        listEnvWithVarCount({
            scope: scope ?? "",
            projectId: projectId ?? ""
        }).then((res)=>{
            setEnvs(res)
        }).finally(()=>{
            setLoading(false)
        })
    },[])

    if(loading){
        return (
            <div className="p-8">
                <FancyLoader></FancyLoader>
            </div>
        )
    }

    return (
        <div className="p-8">
        {/* Header */}
        <div className="flex items-center justify-between mb-8">
            <h1 className="text-2xl font-semibold">Environment Groups</h1>
            <div className="flex items-center gap-3">
                <NavLink
                    to={`/new/env-groups/${scope}/${projectId?`${projectId}/`:""}`}
                >
                    <button className="flex items-center gap-2 border px-4 py-2 rounded-md text-sm hover:bg-gray-50">
                        <Plus className="w-4 h-4" /> New Environment Group
                    </button>          
                </NavLink>
            
            </div>
        </div>

        {/* Search */}
        <div className="relative mb-6 max-w-3xl">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
            <input
            type="text"
            placeholder="Search Environment Groups"
            className="w-full pl-10 pr-4 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-black"
            />
        </div>

        {/* Table */}
        <div className="border rounded-lg overflow-hidden">
            <table className="w-full text-sm">
            <thead className="bg-gray-50">
                <tr className="text-left text-gray-600">
                <th className="px-4 py-3 font-medium">ENV GROUP NAME</th>
                <th className="px-4 py-3 font-medium">ENVIRONMENT</th>
                <th className="px-4 py-3 font-medium">ENV VARS</th>
                <th className="px-4 py-3 font-medium">SECRET FILES</th>
                <th className="px-4 py-3 font-medium">UPDATED ↓</th>
                </tr>
            </thead>
            <tbody>
                {envs?.map((r) => (
                <tr key={r?.id} className="border-t hover:bg-gray-50">
                    <td className="px-4 py-3 text-blue-600 font-medium hover:underline cursor-pointer">
                    {r?.name}
                    </td>
                    <td className="px-4 py-3 text-gray-500">--</td>
                    <td className="px-4 py-3">{r.variable_count}</td>
                    <td className="px-4 py-3">{0}</td>
                    <td className="px-4 py-3 text-gray-500">{`${getYearsAndMonthsDiff(r.updatedAt, Date.now().toString())?.years}years ${getYearsAndMonthsDiff(r.updatedAt, Date.now().toString())?.months}mo`}</td>
                </tr>
                ))}
            </tbody>
            </table>
        </div>
        </div>
    );
}
