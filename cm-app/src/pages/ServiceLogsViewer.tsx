import { useEffect, useRef, useState, useCallback } from "react"
import { LogSearchBar} from "../components/LogSearchbar"
import { AwaitingLogsCard } from "../components/AwaitLog"
import { data, useParams } from "react-router-dom"
import { convertDates } from "../lib/apiFetch"
import {cancellableTask} from "../lib/logs"
import {nowISO, subtractMs,parseRelative, fetchLogs, RANGE_WINDOW_MS, getNewestTs, getOldestTs, fetchLogsWithScroll, fetchLogsSearch} from "../lib/logs"
import { useServiceContext, type ServiceContextType } from "../contexts/ServiceContext"
import type { Label, TimeRange } from "../models/logs"
/* =======================
   Types
======================= */

type LogMessage = {
  pod: string
  container?: string
  message: string
  time?: string
}

/* =======================
   Component
======================= */

export function PodLogsViewer({
  height = 600,
}: {
  height?: number
}) {
  const [logs, setLogs] = useState<LogMessage[]>([])
  const [labels, setLabels] = useState<Label[]>([])
  const [isAtBottom, setIsAtBottom] = useState(true)
  const [msg, setMsg] = useState("")
  const [timeRange, setTimeRange] = useState<TimeRange>({
    type: "relative",
    start: undefined,
    end: undefined,
    range: "5m"
  })
  const {id,version, podid } = useParams()
  const lastScrollY = useRef(0);
  const loadingContainer = useRef(null)
  const parentContainer = useRef(null)
  const containerRef = useRef<HTMLDivElement | null>(null)
  const logsRef = useRef<HTMLDivElement|null>(null)
  const topRef = useRef(null);
  const bottomRef = useRef(null);
  const isPausedRef = useRef(false)
  const fetching = useRef(false);
  const lastLogTime = useRef(undefined);
  const firstLogTime = useRef(undefined);
  const fetchPromise = useRef({promise: undefined, cancel: undefined});
  const abortcontroller = useRef<AbortController>(new AbortController())
  const cancellation = useRef(()=>{})
  
  const {service} = useServiceContext()


  const setLogsProxy = (logsc)=>{
    setLogs(logsc)
  }

  const getLabels = ()=>{
    
    console.log(service)
    let labelsCopy = {}

    labelsCopy['cm-deployment-label.keyword'] = [`deployment-${service?.deployment_name}`]
    
    if(version!=undefined&&version!=""){
      labelsCopy['app.kubernetes.io/cm-log.keyword'] = [`${service?.deployment_name}-${version}`]
    }

    if(podid!=undefined&&podid!=""){
      labelsCopy['pod_kw'] = [`${service?.deployment_name}-${version}`]
    }

    for(let i=0; i<labels.length; i++){
      if(labels[i].key!=undefined&&labels[i].value!=undefined){
        if(labelsCopy[labels[i].key]!=undefined){
          labelsCopy[labels[i].key] = [...labelsCopy[labels[i].key], labels[i].value] 
        }else{
          labelsCopy[labels[i].key] = [labels[i].value]
        }
      }
    }

    return labelsCopy
  }

  function createLogNode(log, i) {
      const div = document.createElement("div");
      div.className = "mb-1";
      div.setAttribute("key", i);

      const pod = document.createElement("span");
      pod.className = "text-blue-400";
      pod.textContent = `[${log.pod}]`;

      const space1 = document.createTextNode(" ");

      const container = document.createElement("span");
      container.className = "text-purple-400";
      container.textContent = log.container;

      const space2 = document.createTextNode(" ");

      const time = document.createElement("span");
      time.className = "text-gray-500";
      time.textContent = log.time;

      const message = document.createElement("span");
      message.className = "ml-2 break-words";
      message.textContent = log.message;

      div.appendChild(pod);
      div.appendChild(space1);
      div.appendChild(container);
      div.appendChild(space2);
      div.appendChild(time);
      div.appendChild(message);

      return div;
  }

  function stopLoading(){
    if(loadingContainer.current.style.visibility=="visible"){
      loadingContainer.current.style.visibility = "hidden"
      loadingContainer.current.style.display = "none"
    }

    if(parentContainer.current.style.visibility=="hidden"){
      parentContainer.current.style.visibility = "visible"
    }
  }

  function addNewNodes(node, logs, reset) {
      if (!node || !logs?.length) return;
      stopLoading()
      if (reset) {
        node.replaceChildren();
      }
      if (node.children.length > 10000) {
        const range = document.createRange();
        range.setStartBefore(node.firstElementChild);
        range.setEndBefore(node.children[3000]);
        range.deleteContents();
      }
      const fragment = document.createDocumentFragment();
      for (let i = 0; i < logs.length; i++) {
        fragment.appendChild(createLogNode(logs[i], i));
      }
      node.appendChild(fragment);
  }

  function addOldNodes(node, logs) {
      if (!node || !logs?.length) return;

      const fragment = document.createDocumentFragment();

      for (let i = 0; i < logs.length; i++) {
        fragment.appendChild(createLogNode(logs[i], i));
      }

      node.insertBefore(fragment, node.firstChild);
  }

  useEffect(() => {
    const root = containerRef.current;
    if (!root) return;

    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {

          if (entry.target ==bottomRef.current&&!entry.isIntersecting){
            setIsAtBottom(false)
          }

          if (!entry.isIntersecting) continue;

          if (entry.target === bottomRef.current) {
            isPausedRef.current = false
            setIsAtBottom(true)
            if(timeRange.type=="absolute"){
              if(!fetching.current){
                fetching.current=true
                abortcontroller.current = new AbortController()
                getNewLogs()?.then((data)=>{
                  if (data.logs.length>0){

                    lastLogTime.current = data.logs[data.logs.length-1].time__obj
                    addNewNodes(logsRef.current, data.logs)
                    fetching.current=false
                  }
                }).catch((err)=>{
                  if (err.name === 'AbortError') {
                    console.log('Fetch aborted');
                  } else {
                    console.error('Uh oh, an error!', err);
                  }
                })
                  
              }else{
                abortcontroller.current.abort()
                fetching.current=true
                abortcontroller.current = new AbortController()
                getNewLogs()?.then((data)=>{
                  if (data.logs.length>0){
                    lastLogTime.current = data.logs[data.logs.length-1].time__obj
                    addNewNodes(logsRef.current, data.logs)
                    fetching.current=false
                  }
                }).catch((err)=>{
                  if (err.name === 'AbortError') {
                    console.log('Fetch aborted');
                  } else {
                    console.error('Uh oh, an error!', err);
                  }
                }) 
              }
            }
          }

          if (entry.target === topRef.current) {
            isPausedRef.current = true
            if(!fetching.current){
              fetching.current=true
              abortcontroller.current = new AbortController()
              getOldLogs()?.then(()=>{
                fetching.current = false
              }).catch((err)=>{
                if (err.name === 'AbortError') {
                  console.log('Fetch aborted');
                } else {
                  console.error('Uh oh, an error!', err);
                }
              })
          
            }else{
              abortcontroller.current.abort()
              fetching.current=true
              abortcontroller.current = new AbortController()
              getOldLogs()?.then(()=>{
                fetching.current = false
              }).catch((err)=>{
                if (err.name === 'AbortError') {
                  console.log('Fetch aborted');
                } else {
                  console.error('Uh oh, an error!', err);
                }
              })
            }
          }
        }
      },
      {
        root,           // observe relative to container
        rootMargin: "200px",
        threshold: 0
      }
    );

    if (topRef.current) observer.observe(topRef.current);
    if (bottomRef.current) observer.observe(bottomRef.current);

    return () => observer.disconnect();
  }, []);


  //  useEffect(() => {
  //     const handleScroll = () => {
  //       const currentScrollY = window.scrollY;

  //       if (currentScrollY > lastScrollY.current) {
  //         isPausedRef.current = false
  //       } else if (currentScrollY < lastScrollY.current) {
  //         isPausedRef.current = true
  //       }

  //       lastScrollY.current = currentScrollY;
  //     };

  //     window.addEventListener("scroll", handleScroll);

  //     return () => window.removeEventListener("scroll", handleScroll);
  //   }, []);

  const getOldLogs = ()=>{

    if(id!=undefined){
      let oldest = firstLogTime.current;
      if (!oldest||oldest==undefined){
        return
      }

      let Start;
      let End=oldest;

      if(timeRange.type=="relative"){
        Start = subtractMs(oldest, parseRelative(timeRange.range))
      }else if(timeRange.type=="absolute"){
        Start = timeRange.start;
      }
 
      return fetchLogsSearch({
                                Labels: getLabels(),
                                StartTime: Start,
                                EndTime: End,
                                Message: msg,
                                ServiceId: parseInt(id),
                                Direction: "up"
                            },
                            abortcontroller.current.signal
                          )
                            .then((data)=>{
                                firstLogTime.current = data.logs[0].time__obj
                                if (data.logs.length>0) {
                                  addOldNodes(logsRef.current, data.logs)
                                }
                            })
        
      
    }
  }

  const getNewLogs = ()=>{

    if(id!=undefined){
      
      let newest = lastLogTime.current
      let EndTime = new Date().toISOString()
      if (newest==undefined){
        let to: string = nowISO()

        if (timeRange.type === "relative") {
          // relative
          newest = subtractMs(to, parseRelative(timeRange.range))
        }else if(timeRange.type === "absolute"&&timeRange.start!=undefined&&timeRange.end!=undefined){
          newest = timeRange.start
          EndTime = timeRange.end
        }
      }

      return  fetchLogsSearch(
        {
          Labels: getLabels(),
          StartTime: newest,
          EndTime: EndTime,
          Message: msg,
          ServiceId: parseInt(id),
          Direction: "down"
        },
        abortcontroller.current.signal
      )
    }
  }

  useEffect(() => {
    
    if (id!=undefined){
      if (timeRange.type == "relative") {

        const interval = setInterval(async () => {
          if (isPausedRef.current) return
          if(!fetching.current){
            fetching.current=true
            abortcontroller.current = new AbortController()            
            getNewLogs()?.then((data)=>{
              if (data.logs.length>0){

                lastLogTime.current = data.logs[data.logs.length-1].time__obj
                addNewNodes(logsRef.current, data.logs)
                fetching.current=false
              }
            }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
          }else{
            abortcontroller.current.abort()
            fetching.current=true
            abortcontroller.current = new AbortController()
            getNewLogs()?.then((data)=>{
              if (data.logs.length>0) {
                lastLogTime.current = data.logs[data.logs.length-1].time__obj
                addNewNodes(logsRef.current, data.logs)
                fetching.current=false
              }
            }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
          }
        
        }, 5000)
        if(!fetching.current){
          fetching.current=true
          abortcontroller.current = new AbortController()
          getNewLogs()?.then((data)=>{
            if(data.logs.length>0){
              lastLogTime.current = data.logs[data.logs.length-1].time__obj
              firstLogTime.current = data.logs[0].time__obj
              addNewNodes(logsRef.current, data.logs, true)
              fetching.current=false
            }
          }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
        }else{
          abortcontroller.current.abort()
          abortcontroller.current = new AbortController()
          fetching.current=true
          getNewLogs()?.then((data)=>{
              if (data.logs.length>0) {
                lastLogTime.current = data.logs[data.logs.length-1].time__obj
                firstLogTime.current = data.logs[0].time__obj
                addNewNodes(logsRef.current, data.logs, true)
                fetching.current=false
              }
          }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
        }
        return () => clearInterval(interval)
      }

      if (timeRange.type=="absolute"){
        if(!fetching.current){
          fetching.current=true
          abortcontroller.current = new AbortController()
          getNewLogs()?.then((data)=>{
              if (data.logs.length>0) {
                lastLogTime.current = data.logs[data.logs.length-1].time__obj
                firstLogTime.current = data.logs[0].time__obj
                addNewNodes(logsRef.current, data.logs, true)
                fetching.current=false
              }
          }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
        }else{
          abortcontroller.current.abort()
          abortcontroller.current = new AbortController()
          fetching.current=true
          getNewLogs()?.then((data)=>{
              if (data.logs.length>0) {
                lastLogTime.current = data.logs[data.logs.length-1].time__obj
                firstLogTime.current = data.logs[0].time__obj
                addNewNodes(logsRef.current, data.logs, true)
                fetching.current=false
              }
          }).catch((err)=>{
              if (err.name === 'AbortError') {
                console.log('Fetch aborted');
              } else {
                console.error('Uh oh, an error!', err);
              }
            })
        }

      }
    }
  }, [msg, timeRange, id, service])



  /* =======================
     Scroll detection
  ======================= */

  // useEffect(() => {
  //   const el = containerRef.current
  //   if (!el) return

  //   const onScroll = () => {
  //     const threshold = 20
  //     const atBottom =
  //       el.scrollHeight - el.scrollTop - el.clientHeight < threshold

  //     setIsAtBottom(atBottom)
  //   }

  //   el.addEventListener("scroll", onScroll)
  //   return () => el.removeEventListener("scroll", onScroll)
  // }, [])

  /* =======================
     Auto scroll
  ======================= */

  // useEffect(() => {
  //   if (!isAtBottom) return
  //   const el = containerRef.current
  //   if (!el) return

  //   el.scrollTop = el.scrollHeight
  // }, [logs, isAtBottom])

  /* =======================
     Scroll to bottom
  ======================= */

  const scrollToBottom = () => {
    const el = containerRef.current
    if (el) el.scrollTop = el.scrollHeight
    setIsAtBottom(true)
  }

  /* =======================
     Render
  ======================= */

  return (
    <div className="relative">
      <LogSearchBar
        value={msg}
        onSearchChange={setMsg}
        onTimeRangeChange={setTimeRange}
        timeRange={timeRange}
      ></LogSearchBar>
      <div id="awaiting-log-card" ref={loadingContainer}  style={{visibility: "visible"}}>
        <AwaitingLogsCard></AwaitingLogsCard>
      </div>
      <div id="logging-container" ref={parentContainer} style={{visibility: "hidden"}}>
        <div
          ref={containerRef}
          className="bg-black text-green-400 p-4 mb-3 rounded-lg overflow-auto font-mono text-sm"
          style={{ height }}
        >
          <div ref={topRef} />
          <div ref={logsRef}>
            {logs.map((log, i) => (
              <div key={i} className="mb-1">
                <span className="text-blue-400">[{log.pod}]</span>{" "}
                <span className="text-purple-400">{log.container}</span>{" "}
                <span className="text-gray-500">{log.time}</span>
                <span className="ml-2 break-words">{log.message}</span>
              </div>
            ))}
          </div>
          <div ref={bottomRef} />

        </div>

        {!isAtBottom && (
          <button
            onClick={scrollToBottom}
            className="absolute bottom-3 right-3 bg-gray-800 text-white px-3 py-1 rounded-md shadow-md hover:bg-gray-700 transition"
          >
            Scroll to latest
          </button>
        )}
      </div>
      {logs.length==0?
      <>
        
      </>:
      <>
              
      </>
      }

      
    </div>
  )
}
