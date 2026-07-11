import { StatusBadge, RuntimeBadge } from "./Utils";
import { Globe, MoreHorizontal, Trash2 } from "lucide-react";
import type { ServiceListItemDTO } from "../models/services";
import { NavLink } from "react-router-dom";
import AddNewDropdown from "./AddButton";

export function ServicesList({ services, projectId , deleteService}: { services: ServiceListItemDTO[], projectId: string, deleteService: (id: any)=>void }) {
  return (
    <>
      <table className="w-full text-sm">
        <thead className="text-gray-500 border-b">
          <tr>
            <th className="text-left py-2 font-medium">SERVICE NAME</th>
            <th className="text-left py-2 font-medium">STATUS</th>
            <th className="text-left py-2 font-medium">Container Type</th>
            <th className="text-left py-2 font-medium">Request Cpu</th>
            <th className="text-left py-2 font-medium">Request Memory</th>
            <th className="text-left py-2 font-medium">Limit Cpu</th>
            <th className="text-left py-2 font-medium">Limit Memory</th>
            <th className="text-right py-2 font-medium">UPDATED ↓</th>
            <th className="text-right py-2 font-medium">Actions</th>
          </tr>
        </thead>
        <tbody>
          {services.map((service) => (
            <tr
              key={service.name}
              className="border-b last:border-b-0 hover:bg-gray-50"
            >
              <td className="py-3 flex items-center gap-2 font-medium text-gray-900">
                <Globe size={16} className="text-gray-400" />
                <NavLink to={`/services/${projectId}/${service.id}`}>
                  <span className="hover:underline cursor-pointer">
                    {service.name}
                  </span>
                </NavLink>
              </td>
              <td>
                <StatusBadge status={service.status} />
              </td>
              <td>
                <RuntimeBadge value={service.container_type} />
              </td>
              <td className="text-gray-700">{service.request_cpu}</td>
              <td className="text-gray-700">{service.request_memory}</td>
              <td className="text-gray-700">{service.limit_cpu}</td>
              <td className="text-gray-700">{service.limit_memory}</td>
              <td className="text-right text-gray-500">
                {service.updated}
                <button className="ml-4 text-gray-400 hover:text-gray-600">
                  <MoreHorizontal size={16} />
                </button>
              </td>
              <td className="text-gray-700">  
                <button
                  type="button"
                  onClick={()=>{deleteService(service.id)}}
                  className="
                    inline-flex items-center justify-center
                    rounded-md p-2
                    text-red-600
                    hover:bg-red-50 hover:text-red-700
                    disabled:opacity-50 disabled:cursor-not-allowed
                    transition
                  "
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="mt-4">
        <AddNewDropdown projectId={projectId} align="left" />
      </div>
      
    </>
  );
}
