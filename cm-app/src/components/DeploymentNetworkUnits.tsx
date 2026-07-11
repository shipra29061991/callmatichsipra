import { useEffect, useState } from "react"
import { fetchMetric, extractValue, transformPrometheusData } from "../lib/metrics"
import { MetricLineChart } from "./MetricLineChart"

const URL = "/metrics/network"

export function DeploymentNetworkChart({
  id
}: {
  id: string
}) {
  const [data, setData] = useState<any[]>([])

  useEffect(() => {
    fetchMetric(URL, id).then((res)=>{
    
          const chartData = transformPrometheusData(res)
    
          setData(chartData)
        })
    const interval = setInterval(async () => {
          const res = await fetchMetric(URL, id)
    
          const chartData = transformPrometheusData(res)
    
          setData(chartData)
        }, 50000)

    return () => clearInterval(interval)
  }, [id])

  return (
    <MetricLineChart
      data={data}
      label="Network Usage"
      unit="bytes"
    />
  )
}
