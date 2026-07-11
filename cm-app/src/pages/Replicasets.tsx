import { useEffect, useState } from "react"
import { useParams } from "react-router-dom"
import { getServiceReplicaSet } from "../lib/services"

type Pod = {
  name: string
  phase: string
  reason?: string
  message?: string
}


type ReplicaSetMetrics = {
  cpuAvgPct?: number    // 0–100
  memoryAvgPct?: number // 0–100
}


type ReplicaSetCardProps = {
  version: number
  name: string
  isLive: string
  failed: boolean
  rollback: boolean
  labels: Record<string, string|undefined>
  pods?: Pod[]
  metrics?: ReplicaSetMetrics
  onReplicaSetLogs?: () => void
  onPodLogs?: (podName: string) => void
  onPodShell?: (podName: string) => void
}


function Meter({
  label,
  value,
  warnAt = 70,
  dangerAt = 90,
}: {
  label: string
  value?: number
  warnAt?: number
  dangerAt?: number
}) {
  if (value == null) {
    return (
      <div className="text-xs text-gray-400">
        {label}: —
      </div>
    )
  }

  const color =
    value >= dangerAt
      ? "bg-red-500"
      : value >= warnAt
      ? "bg-amber-500"
      : "bg-green-500"

  return (
    <div className="space-y-1">
      <div className="flex justify-between text-xs text-gray-600">
        <span>{label}</span>
        <span className="font-mono">{value.toFixed(1)}%</span>
      </div>
      <div className="h-2 rounded-full bg-gray-100 overflow-hidden">
        <div
          className={`h-full ${color} transition-all`}
          style={{ width: `${Math.min(value, 100)}%` }}
        />
      </div>
    </div>
  )
}



export function ReplicaSetCard({
  version,
  name,
  isLive,
  failed,
  rollback,
  labels,
  pods = [],
  metrics,
  onReplicaSetLogs,
  onPodLogs,
  onPodShell
}: ReplicaSetCardProps) {

  const statusStyles = isLive=="live"
    ? "bg-green-50 border-green-500 text-green-700"
    : isLive=="failed"
    ? "bg-red-50 border-red-500 text-red-700"
    : isLive=="upcoming"
    ? "bg-amber-50 border-amber-500 text-amber-700"
    : isLive=="rollback"
    ? "bg-stone-50 border-stone-500 text-stone-700"
    : "bg-slate-50 border-slate-400 text-slate-600"

  return (
    <div className="rounded-xl border bg-white shadow-sm hover:shadow-md transition-shadow flex flex-col">
      {/* Header */}
      <div className={`border-l-4 ${statusStyles} px-4 py-3 rounded-t-xl`}>
        <div className="flex items-center justify-between">
          <span className="text-sm font-semibold uppercase tracking-wide">
            v{version}
          </span>
          <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-white/60">
            {isLive}
          </span>
          {onReplicaSetLogs && (
            <button
              onClick={onReplicaSetLogs}
              className="text-xs px-2 py-0.5 rounded-md border bg-white hover:bg-gray-50 font-medium"
            >
              Logs
            </button>
          )}
        </div>
        <div className="mt-1 text-sm font-mono text-gray-800 truncate">
          {name}
        </div>
      </div>

      {metrics && (
        <div className="px-4 py-3 border-t">
          <div className="text-xs font-semibold text-gray-500 uppercase mb-2">
            Avg Resource Usage
          </div>

          <div className="space-y-2">
            <Meter label="CPU" value={metrics.cpuAvgPct} />
            <Meter label="Memory" value={metrics.memoryAvgPct} />
          </div>
        </div>
      )}

      {/* Pods section */}
      {pods.length > 0 && (
        <div className="px-4 py-3 border-t">
          <div className="text-xs font-semibold text-gray-500 uppercase mb-2">
            Pods
          </div>
          <ul className="space-y-1">
            {pods.map((pod) => (
              <li
                key={pod.name}
                className="flex items-center justify-between text-sm gap-2"
              >
                <span className="font-mono truncate max-w-[45%]">
                  {pod.name}
                </span>

                <div className="flex items-center gap-2">
                  <span
                    className={`text-xs font-medium ${
                      pod.phase === "Running"
                        ? "text-green-600"
                        : "text-red-600"
                    }`}
                    title={pod.message}
                  >
                    {pod.reason || pod.phase}
                  </span>

                  {onPodLogs && (
                    <button
                      onClick={() => onPodLogs(pod.name)}
                      className="text-xs px-2 py-0.5 rounded-md border hover:bg-gray-50"
                    >
                      Logs
                    </button>
                  )}

                  {onPodShell && pod.phase === "Running" && (
                    <button
                      onClick={() => onPodShell(pod.name)}
                      className="text-xs px-2 py-0.5 rounded-md border hover:bg-gray-50"
                    >
                      Shell
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Details */}
      <div className="px-4 py-3 border-t mt-auto">
        <div className="text-xs font-semibold text-gray-500 uppercase mb-2">
          Labels
        </div>

        <div className="flex flex-wrap gap-1">
          {Object.entries(labels).map(([key, value]) => (
            <span
              key={key}
              className="text-xs bg-gray-100 text-gray-700 px-2 py-0.5 rounded-md font-mono"
            >
              {key}={value}
            </span>
          ))}
        </div>
      </div>
    </div>
  )
}


const mockReplicaSetRevisions = [
  {
    version: 1,
    name: "my-app-5f7d9c8d7",
    isLive: false,
    failed: false,
    rollback: false,
    labels: {
      app: "my-app",
      version: "v1",
      track: "stable",
    },
  },
  {
    version: 2,
    name: "my-app-6c9d8f4b9",
    isLive: false,
    failed: true,
    rollback: false,
    labels: {
      app: "my-app",
      version: "v2",
      track: "stable",
    },
    pods: [
      {
        name: "my-app-6c9d8f4b9-x9p2k",
        phase: "Pending",
        reason: "ImagePullBackOff",
        message: "Back-off pulling image repo/my-app:v2",
      },
      {
        name: "my-app-6c9d8f4b9-qw81m",
        phase: "Pending",
        reason: "ErrImagePull",
        message: "rpc error: image not found",
      },
    ],
  },
  {
    version: 3,
    name: "my-app-7bd9cf88f",
    isLive: false,
    failed: true,
    rollback: false,
    labels: {
      app: "my-app",
      version: "v3",
      track: "canary",
    },
    pods: [
      {
        name: "my-app-7bd9cf88f-zzk72",
        phase: "CrashLoopBackOff",
        reason: "CrashLoopBackOff",
        message: "Back-off restarting failed container",
      },
    ],
  },
  {
    version: 4,
    name: "my-app-84b6cdd9f",
    isLive: true,
    failed: false,
    rollback: true,
    labels: {
      app: "my-app",
      version: "v1.1.1",
      track: "stable",
      rollback: "true",
    },
  },
]



export function ReplicaSets(){

    const[replicaSetRevisions, setReplicaSetRevisions] = useState([])

    const {id} = useParams()

    useEffect(()=>{

        getServiceReplicaSet(id).then((res)=>{
            setReplicaSetRevisions(res)
        })

    },[])


    return(
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
            {replicaSetRevisions?.map((rs) => (
                <ReplicaSetCard
                    key={rs.version}
                    version={rs.version}
                    name={rs.name}
                    isLive={rs.isLive}
                    failed={rs.failed}
                    rollback={rs.rollback}
                    labels={rs.labels}
                    pods={rs.pods}
                />
            ))}
        </div>

    )

}


export default ReplicaSets