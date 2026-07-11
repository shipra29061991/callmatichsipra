import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  ResponsiveContainer,
  Label,
} from "recharts"

type Point = {
  time: string
  value: number
}

export function MetricLineChart({
  data,
  label,
  unit,
}: {
  data: Point[]
  label: string
  unit: string
}) {
  return (
    <ResponsiveContainer width="100%" height={300}>
      <LineChart data={data}>
        <XAxis dataKey="time" >
            <Label
              value={label}
              position="top"
              offset={10}
              style={{ fontSize: 14, fontWeight: 600 }}
            />
        </XAxis>
        <YAxis />
        <Tooltip formatter={(v: number) => `${v.toFixed(2)} ${unit}`} />
        <Line
          type="monotone"
          dataKey="value"
          strokeWidth={2}
          dot={false}
          name={label}
        />
      </LineChart>
    </ResponsiveContainer>
  )
}
