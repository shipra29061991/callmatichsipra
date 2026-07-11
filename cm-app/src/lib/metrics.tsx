import { apiFetch } from "./apiFetch"

export async function fetchMetric(
  url: string,
  id: string
) {
  const res = await apiFetch(
    `${url}?serviceId=${id}`
  )

  return res
}

export function extractValue(promResponse: any): number {
  return Number(
    promResponse?.data?.result?.[0]?.value?.[1] ?? 0
  )
}


export const transformPrometheusData = (res: any) => {
  const result = res?.data?.result?.[0]
  if (!result) return []

  // RANGE query
  if (result.values) {
    return result.values.map(([ts, val]: [number, string]) => ({
      time: new Date(ts * 1000).toLocaleTimeString(),
      value: Number(val),
    }))
  }

  // INSTANT query
  if (result.value) {
    const [ts, val] = result.value
    return [
      {
        time: new Date(ts * 1000).toLocaleTimeString(),
        value: Number(val),
      },
    ]
  }

  return []
}