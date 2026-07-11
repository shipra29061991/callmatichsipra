import { useEffect, useState } from "react"
import { fetchMetric, transformPrometheusData } from "../lib/metrics"
import { MetricLineChart } from "./MetricLineChart"

const URL = "/metrics/memory"

export function DeploymentMemoryChart({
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
        label="Memory Usage"
        unit="MB"
      />
     
    
  )
}
