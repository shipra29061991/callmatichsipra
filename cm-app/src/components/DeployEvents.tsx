import {
  CheckCircle,
  CircleX,
  Upload,
  RotateCcw,
  Filter,
  ChevronDown,
} from "lucide-react";
import { useEffect, useState } from "react";
import type { DeploymentEvent } from "../models/services";
import { getServiceEvents } from "../lib/services";
import { NavLink, useParams } from "react-router-dom";


export default function DeployEvents() {

  const {id} = useParams();

  const [events, setEvents] = useState<DeploymentEvent[]>([])

  useEffect(()=>{
    if (id!=undefined){
      getServiceEvents(id).then((res)=>{
        setEvents(res);
      })
    }
    
  },
  [id])

  return (
    <div className="bg-white border rounded-md">
      {/* Header */}
      <div className="p-4 border-b">
        <button className="flex items-center gap-2 text-sm border px-3 py-2 rounded-md hover:bg-gray-50">
          <Filter size={14} />
          Filter events
          <span className="bg-gray-100 px-2 py-0.5 rounded text-xs">
            31
          </span>
          <ChevronDown size={14} />
        </button>
      </div>

      {/* List */}
      <div className="divide-y">
        {events.map((event) => (
          <EventRow key={event.id} event={event} />
        ))}
      </div>
    </div>
  );
}


function EventIcon({eventStatus}:{eventStatus: any}){

  return(
    <>
      {
        eventStatus=="DEPLOY_STARTED"&&
        <>
          <Upload className="text-gray-400 mt-1" size={20}></Upload>
        </>
      }
      {
        eventStatus=="DEPLOY_LIVE"&&
        <>
          <CheckCircle className="text-green-600 mt-1" size={20} ></CheckCircle>
        </>     
      }

      {
        eventStatus=="DEPLOY_FAILED"&&
        <>
          <CircleX className="text-red-600 mt-1" size={20} ></CircleX>
        </>
      }
      {
        eventStatus=="BUILD_FAILED"&&
        <>
          <CircleX className="text-red-600 mt-1" size={20} ></CircleX>
        </>
      }

      {
        eventStatus=="IMAGE_PULL_FAILED"&&
        <>
          <CircleX className="text-red-600 mt-1" size={20} ></CircleX>
        </>
      }

    </>

    

  )

}


function EventRow({ event }:{event: any}) {


  const {projectid, id} = useParams()

  return (
    <div className="flex justify-between items-start px-6 py-5">
      <div className="flex gap-4">
        {/* Icon */}
        <EventIcon eventStatus={event.status}></EventIcon>
        {/* Content */}
        <div>
          <p className="text-sm">
            <NavLink to={`/services/${projectid}/${id}/logs/${event.version}`}>
              <span className="text-purple-600 font-medium cursor-pointer hover:underline">
                {event.title}
              </span>
            </NavLink>
            {": "}
            <span className="text-gray-900">{event.message}</span>
          </p>

          <p className="text-sm text-gray-600 mt-1">
            {event.message.includes("Render") ||
            event.message.includes("Manually")
              ? event.message
              : null}
          </p>

          <p className="text-xs text-gray-500 mt-2">
            {event.time}
          </p>
        </div>
      </div>

      {/* Rollback */}
      {event.statue=="DEPLOY_STARTED" && (
        <button className="flex items-center gap-2 border px-3 py-2 rounded-md text-sm hover:bg-gray-50">
          <RotateCcw size={14} />
          Rollback
        </button>
      )}
    </div>
  );
}
