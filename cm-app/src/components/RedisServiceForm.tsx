import { useEffect, useMemo, useState } from "react";
import type { Dispatch, ReactNode, SetStateAction } from "react";
import InstanceTypeOptions from "./InstanceTypes";
import { listInstanceTypes } from "../lib/settings";
import { redisMaxConnections } from "../lib/redis";

type InstanceType = {
  ID: number;
  CPU: string;
  RAM: string;
  Order: number;
};

type Props = {
  serviceobj: any;
  setServiceObj: Dispatch<SetStateAction<any>>;
  edit: boolean;
  incrementLoading: () => void;
  decrementLoading: () => void;
};

export default function RedisServiceForm({
  serviceobj,
  setServiceObj,
  edit,
  incrementLoading,
  decrementLoading,
}: Props) {
  const [instanceTypes, setInstanceTypes] = useState<InstanceType[]>([]);

  const updateServiceObj = (patch: Record<string, any>) => {
    setServiceObj((current: any) => ({ ...current, ...patch }));
  };

  useEffect(() => {
    incrementLoading();
    listInstanceTypes("redis").then((res) => {
      const instances = [...res.data].sort((a, b) => a.Order - b.Order);
      setInstanceTypes(instances);

      if (instances.length > 0 && !serviceobj.instanceRequests) {
        updateServiceObj({
          instanceRequests: instances[0].ID,
          instanceLimits: instances[0].ID,
          maxConnections: redisMaxConnections(instances[0]),
        });
      }
    }).finally(() => {
      decrementLoading();
    });
  }, []);

  const selectedInstance = useMemo(
    () => instanceTypes.find((item) => item.ID === serviceobj.instanceRequests),
    [instanceTypes, serviceobj.instanceRequests],
  );

  useEffect(() => {
    if (!selectedInstance) {
      return;
    }

    const nextMaxConnections = redisMaxConnections(selectedInstance);
    if (serviceobj.maxConnections !== nextMaxConnections || serviceobj.instanceLimits !== selectedInstance.ID) {
      updateServiceObj({
        instanceLimits: selectedInstance.ID,
        maxConnections: nextMaxConnections,
      });
    }
  }, [selectedInstance]);

  return (
    <div className="bg-white p-6 space-y-6">
      <FormRow
        label="Name"
        description="A unique name for this Redis instance."
      >
        <input
          type="text"
          value={serviceobj.name}
          disabled={!edit}
          onChange={(e) => updateServiceObj({ name: e.target.value })}
          className="w-full px-3 py-2 border rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-purple-300"
        />
      </FormRow>

      <FormRow
        label="Instance Size"
        description="Choose the CPU and memory allocation for Redis."
      >
        <InstanceTypeOptions
          instances={instanceTypes}
          value={serviceobj.instanceRequests}
          onChange={(id) => updateServiceObj({ instanceRequests: id, instanceLimits: id })}
          edit={edit}
        />
      </FormRow>

      <FormRow
        label="Connection Limit"
        description="`maxclients` is applied automatically based on the selected Redis instance size."
      >
        <div className="rounded-md border bg-gray-50 px-4 py-3 text-sm text-gray-700">
          {serviceobj.maxConnections ?? redisMaxConnections(selectedInstance)} max connections
        </div>
      </FormRow>

      <FormRow
        label="Persistence"
        description="Redis data is stored on a mounted persistent volume at `/data`."
      >
        <div className="rounded-md border bg-gray-50 px-4 py-3 text-sm text-gray-700">
          5Gi persistent volume with append-only mode enabled
        </div>
      </FormRow>

      <FormRow
        label="Network"
        description="Redis is created as a private internal service on port 6379."
      >
        <div className="rounded-md border bg-gray-50 px-4 py-3 text-sm text-gray-700">
          Private ClusterIP service on port 6379
        </div>
      </FormRow>
    </div>
  );
}

function FormRow({ label, description, children }:{label: string, description: string, children: ReactNode}) {
  return (
    <div className="grid grid-cols-12 gap-6 items-start">
      <div className="col-span-4">
        <label className="font-medium text-sm">{label}</label>
        <p className="text-sm text-gray-600 mt-1">{description}</p>
      </div>

      <div className="col-span-8">{children}</div>
    </div>
  );
}
