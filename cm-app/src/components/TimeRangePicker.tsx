import { useState, useRef, useEffect } from "react";
import { Calendar } from "lucide-react";

const ranges = [
  { label: "Last 5 minutes", value: "5m" },
  { label: "Last 10 minutes", value: "10m" },
  { label: "Last 15 minutes", value: "15m" },
  { label: "Last 30 minutes", value: "30m" },
  { label: "Last 1 hour", value: "1h" },
  { label: "Last 24 hours", value: "24h" },
  { label: "Last 7 days", value: "7d" },
  { label: "Last 30 days", value: "30d" },
];

export default function TimeRangePicker({ timeRange, onChange }) {
  const [open, setOpen] = useState(false);
  const [mode, setMode] = useState("relative");
  const [selected, setSelected] = useState(ranges[0]);
  const [start, setStart] = useState("");
  const [end, setEnd] = useState("");
  const ref = useRef(null);

  useEffect(() => {
    const handler = (e) => {
      if (!ref.current?.contains(e.target)) setOpen(false);
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  function applyCustom() {
    const value = { start: new Date(start).toISOString(), end: new Date(end).toISOString(), "type": "absolute", range: timeRange.range };
    onChange?.(value);
    setOpen(false);
  }

  function selectRange(r) {
    // setSelected(r);
    onChange?.({ range: r.value, type: "relative", start: timeRange.start, end: timeRange.end });
    setOpen(false);
  }

  useEffect(()=>{
    if(timeRange?.type==="relative"){
      let filteredRange = ranges.filter((r)=>r.value==timeRange.range)
      if(filteredRange.length>1){
        throw new Error("Multiple ranges selected at a time")
      }else if(filteredRange.length==1){
        setSelected(filteredRange[0])
      }else if(filteredRange.length==0){
        setSelected({
          label: "",
          value: ""
        })
      }

    }
  },[timeRange])

  return (
    <div className="relative inline-block text-sm" ref={ref}>
      <button
        onClick={() => setOpen(!open)}
        className="px-3 py-2 border rounded-lg bg-white hover:bg-gray-50 flex items-center gap-2"
      >
        <Calendar className="w-5 h-5" /> {mode === "relative" ? selected.label : <>{timeRange.start}|{timeRange.end}</>}
      </button>

      {open && (
        <div className="absolute right-0 mt-2 w-[420px] bg-white border rounded-xl shadow-lg z-50">
          <div className="flex border-b p-1">
            <button
              onClick={() => setMode("relative")}
              className={`flex-1 p-2 ${
                mode === "relative" ? "bg-gray-100 font-medium" : ""
              }`}
            >
              Quick select
            </button>

            <button
              onClick={() => setMode("absolute")}
              className={`flex-1 p-2 ${
                mode === "absolute" ? "bg-gray-100 font-medium" : ""
              }`}
            >
              Custom
            </button>
          </div>

          {mode === "relative" && (
            <div className="p-2">
              {ranges.map((r) => (
                <div
                  key={r.value}
                  onClick={() => selectRange(r)}
                  className="px-3 py-2 rounded cursor-pointer hover:bg-gray-100"
                >
                  {r.label}
                </div>
              ))}
            </div>
          )}

          {mode === "absolute" && (
            <div className="p-4 space-y-3">
              <div>
                <label className="text-xs text-gray-500">Start time</label>
                <input
                  type="datetime-local"
                  value={start}
                  onChange={(e) => setStart(e.target.value)}
                  className="w-full border rounded p-2 mt-1"
                />
              </div>

              <div>
                <label className="text-xs text-gray-500">End time</label>
                <input
                  type="datetime-local"
                  value={end}
                  onChange={(e) => setEnd(e.target.value)}
                  className="w-full border rounded p-2 mt-1"
                />
              </div>

              <button
                onClick={applyCustom}
                className="w-full bg-blue-600 text-white rounded-lg py-2 hover:bg-blue-700"
              >
                Apply
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}