import { apiFetch } from "./apiFetch";

/**
 * Fetches all available label keys from the logs
 * @returns Promise resolving to an array of label key strings
 */
export async function getLabelKeys(): Promise<string[]> {
  try {
    const response = await apiFetch("/logs/labels/keys");
    return response as string[];
  } catch (error) {
    console.error("Failed to fetch label keys:", error);
    throw error;
  }
}

/**
 * Fetches available label values for a specific label
 * @param label - The label key to fetch values for
 * @param selectedLabels - Object containing other selected labels to filter by (optional)
 * @param size - Maximum number of values to return (default: 50)
 * @returns Promise resolving to an array of label value strings
 */
export async function getLabelValues(
  label: string,
  selectedLabels?: Record<string, string[]>,
  size: number = 50
): Promise<string[]> {
  try {
    const payload = {
      label,
      selectedLabels: selectedLabels || {},
      size,
    };

    const response = await apiFetch("/logs/labels/values", {
      method: "POST",
      body: JSON.stringify(payload),
    });

    return response as string[];
  } catch (error) {
    console.error(`Failed to fetch label values for ${label}:`, error);
    throw error;
  }
}

/**
 * Fetches both label keys and initial values for a specific label
 * @param label - Optional label to fetch initial values for
 * @returns Promise resolving to an object with keys and values
 */
export async function getLabelsAndValues(
  label?: string
): Promise<{ keys: string[]; values: string[] }> {
  try {
    const keys = await getLabelKeys();
    const values = label ? await getLabelValues(label) : [];

    return { keys, values };
  } catch (error) {
    console.error("Failed to fetch labels and values:", error);
    throw error;
  }
}

export function cancellableTask(func: any, params: any, cancellation) {
  let resp = {
    promise: undefined,
    cancel: undefined
  };
  let cancel;
  let promise = new Promise(async (resolve, reject) => {
    try{
      const data = params==undefined?await func():await func(params)
      resolve(data)
    }catch (e){
      reject(e)
    }
    cancellation.current = ()=>{
      reject(new Error("Promise cancelled"))
    }
  });
  resp = {
    promise: promise,
    cancel: cancel
  }

  return resp;
}

export function parseRelative(input: string): number {
  const value = input.trim().toLowerCase()

  const match = value.match(/^(\d+)(s|m|h|d|w)$/)
  if (!match) {
    throw new Error(`Invalid relative time format: "${input}"`)
  }

  const amount = Number(match[1])
  const unit = match[2]

  const multipliers: Record<string, number> = {
    s: 1000,
    m: 60 * 1000,
    h: 60 * 60 * 1000,
    d: 24 * 60 * 60 * 1000,
    w: 7 * 24 * 60 * 60 * 1000,
  }

  return amount * multipliers[unit]
}



export const getNewestTs = (logs: LogMessage[]) =>
  logs.length ? new Date(logs[logs.length - 1].time__obj).toISOString() : undefined

export const getOldestTs = (logs: LogMessage[]) =>
  logs.length ? new Date(logs[0].time__obj).toISOString() : undefined

export const nowISO = () => new Date().toISOString()

export const subtractMs = (iso: string, ms: number) =>
  new Date(new Date(iso).getTime() - ms).toISOString()

export const RANGE_WINDOW_MS = 5 * 60 * 1000 // 5 minutes for scroll-back chunks

export async function fetchLogs({
  serviceId,
  msg,
  from,
  to,
  buildid,
  scrollid
}: {
  serviceId: string
  msg: string
  from: string
  to: string
  buildid: string,
  scrollid: string
}) {

  const params = new URLSearchParams({
    serviceId,
    msg,
    from,
    to,
    buildid,
    scrollid,
  })

  const res = await apiFetch(`/logs?${params.toString()}`)
  
  return res as Promise<{ logs: LogMessage[] }>
}

// New: send LogSearchParams as JSON body to the logs handler.
// The backend currently expects a JSON body (bound with ShouldBindJSON).
export async function fetchLogsSearch(params: LogSearchParams, signal: AbortSignal) {
  // Ensure reasonable defaults so backend query building works
  const body = {
    Labels: params.Labels || {},
    StartTime: params.StartTime ?? null,
    EndTime: params.EndTime ?? null,
    Message: params.Message ?? "",
    From: params.From ?? 0,
    Size: params.Size ?? 100,
    ServiceId: params.ServiceId ?? 0,
    Direction: params.Direction??"down"
  }

  const res = await apiFetch(`/logs/logs`, {
    method: "POST",
    body: JSON.stringify(body),
    signal: signal
  })

  return res as Promise<{ logs: LogMessage[]; scrollId?: string }>
}

export async function fetchLogsWithScroll<T>({
  initialParams,
  onBatch,
  maxBatches = Infinity,
}: {
  initialParams: {
                    serviceId: string
                    msg: string
                    from: string
                    to: string
                    buildid: string,
                    scrollid: string
                }
  onBatch: (logs: T[]) => void | Promise<void>
  maxBatches?: number
}) {
  let scrollId: string | undefined
  let batchCount = 0

  do {
    const params = {
      ...initialParams,
      ...(scrollId ? { scrollId } : {}),
    }

    const res = await fetchLogs(params)

    if (res.logs?.length) {
      onBatch(res.logs)
    }

    scrollId = res.scrollId
    batchCount++

    if (batchCount >= maxBatches) break
  } while (scrollId)

  return
}