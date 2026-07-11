export type LogSearchParams = {
  Labels?: Record<string, string[]>
  // RFC3339 / ISO timestamps (strings) or null
  StartTime?: string | null
  EndTime?: string | null
  Message?: string
  From?: number
  Size?: number
  ServiceId?: number
  Direction: string
}

export type LabelSearchParams = {
  Label: string
  Size?: number
  SelectedLabels?: Record<string, string[]>
}

export type TimeRange = {
  start: string | undefined
  end: string | undefined
  type: string
  range: string 
}

export type Label = {
  key: string|undefined
  value: string|undefined
}