import { useEffect, useMemo, useState, type FormEvent } from "react";
import { Bell, Pencil, Plus, Trash2 } from "lucide-react";
import type {
  OutputEndpoint,
  OutputEndpointField,
  OutputEndpointPlugin,
  OutputEndpointRequest,
} from "../models/outputEndpoints";
import {
  createOutputEndpoint,
  deleteOutputEndpoint,
  listOutputEndpointPlugins,
  listOutputEndpoints,
  updateOutputEndpoint,
} from "../lib/outputEndpoints";

type FormState = {
  name: string;
  plugin: string;
  enabled: boolean;
  config: Record<string, any>;
};

const initialFormState: FormState = {
  name: "",
  plugin: "",
  enabled: true,
  config: {},
};

const secretKeys = ["password", "token", "secret", "apikey", "apiKey"];

function displayValue(field: OutputEndpointField, value: any): string {
  if (value == null) {
    return field.type === "object" ? "{}" : field.type === "list" ? "[]" : "";
  }

  if (field.type === "object" || field.type === "list") {
    return JSON.stringify(value, null, 2) ?? "";
  }

  return String(value);
}

function parseFieldValue(field: OutputEndpointField, value: any) {
  if (field.type === "boolean") {
    return Boolean(value);
  }

  if (field.type === "number") {
    if (value === "" || value == null) {
      return undefined;
    }
    return Number(value);
  }

  if (field.type === "object" || field.type === "list") {
    if (typeof value !== "string") {
      return value;
    }
    const trimmed = value.trim();
    if (!trimmed) {
      return field.type === "object" ? {} : [];
    }
    return JSON.parse(trimmed);
  }

  return value;
}

function visibleSummary(config: Record<string, any> | undefined) {
  return Object.entries(config ?? {})
    .filter(([, value]) => value !== "" && value != null)
    .slice(0, 4)
    .map(([key, value]) => `${key}: ${typeof value === "object" ? JSON.stringify(value) : value}`)
    .join(" · ");
}

export default function OutputEndpointsPage() {
  const [plugins, setPlugins] = useState<OutputEndpointPlugin[]>([]);
  const [endpoints, setEndpoints] = useState<OutputEndpoint[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [form, setForm] = useState<FormState>(initialFormState);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");

  const selectedPlugin = useMemo(
    () => plugins.find((item) => item.plugin === form.plugin) ?? null,
    [plugins, form.plugin]
  );

  useEffect(() => {
    Promise.all([listOutputEndpointPlugins(), listOutputEndpoints()])
      .then(([pluginResp, endpointResp]) => {
        setPlugins(pluginResp);
        setEndpoints(endpointResp);
        if (pluginResp.length > 0) {
          setForm((prev) => ({
            ...prev,
            plugin: prev.plugin || pluginResp[0].plugin,
            config: { ...pluginResp[0].prefill },
          }));
        }
      })
      .finally(() => setLoading(false));
  }, []);

  const reloadEndpoints = async () => {
    const next = await listOutputEndpoints();
    setEndpoints(next);
  };

  const resetForm = () => {
    const firstPlugin = plugins[0];
    setSelectedId(null);
    setForm({
      ...initialFormState,
      plugin: firstPlugin?.plugin ?? "",
      config: { ...(firstPlugin?.prefill ?? {}) },
    });
    setFormError("");
  };

  const startEdit = (endpoint: OutputEndpoint) => {
    const plugin = plugins.find((item) => item.plugin === endpoint.plugin);
    setSelectedId(endpoint.id);
    setForm({
      name: endpoint.name,
      plugin: endpoint.plugin,
      enabled: endpoint.enabled,
      config: {
        ...(plugin?.prefill ?? {}),
        ...(endpoint.config ?? {}),
      },
    });
    setFormError("");
  };

  const setPlugin = (pluginName: string) => {
    const nextPlugin = plugins.find((item) => item.plugin === pluginName);
    setForm((prev) => ({
      ...prev,
      plugin: pluginName,
      config: { ...(nextPlugin?.prefill ?? {}) },
    }));
  };

  const setConfigValue = (field: OutputEndpointField, value: any) => {
    setForm((prev) => ({
      ...prev,
      config: {
        ...prev.config,
        [field.key]: field.type === "boolean" ? Boolean(value) : value,
      },
    }));
  };

  const buildPayload = (): OutputEndpointRequest => {
    const config: Record<string, any> = {};

    for (const field of selectedPlugin?.fields ?? []) {
      const parsed = parseFieldValue(field, form.config[field.key]);
      if (parsed !== undefined) {
        config[field.key] = parsed;
      }
    }

    return {
      name: form.name,
      plugin: form.plugin,
      enabled: form.enabled,
      config,
    };
  };

  const onSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setFormError("");

    try {
      const payload = buildPayload();
      if (selectedId == null) {
        await createOutputEndpoint(payload);
      } else {
        await updateOutputEndpoint(selectedId, payload);
      }
      await reloadEndpoints();
      resetForm();
    } catch (error) {
      setFormError(error instanceof SyntaxError ? "One of the JSON fields is not valid." : "");
      if (!(error instanceof SyntaxError)) {
        throw error;
      }
    } finally {
      setSaving(false);
    }
  };

  const onDelete = async (id: number) => {
    setSaving(true);
    try {
      await deleteOutputEndpoint(id);
      await reloadEndpoints();
      if (selectedId === id) {
        resetForm();
      }
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="p-8">Loading logs...</div>;
  }

  return (
    <div className="min-h-screen bg-slate-50 p-8">
      <div className="mx-auto max-w-7xl space-y-8">
        <section className="rounded-3xl border border-slate-200 bg-white p-8 shadow-sm">
          <div className="flex items-start justify-between gap-6">
            <div className="space-y-3">
              <div className="inline-flex items-center gap-2 rounded-full bg-sky-100 px-3 py-1 text-xs font-semibold uppercase text-sky-800">
                <Bell size={14} />
                Connect Log Shippers
              </div>
              <h1 className="text-3xl font-semibold text-slate-900">Logs</h1>
              <p className="max-w-2xl text-sm text-slate-600">
                Create reusable client log destinations. Multiple logs shippers can be enabled for records and events.
              </p>
            </div>
            <button
              type="button"
              onClick={resetForm}
              className="inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-sm font-medium text-white"
            >
              <Plus size={16} />
              New Log
            </button>
          </div>
        </section>

        <div className="grid gap-8 lg:grid-cols-[1.1fr_0.9fr]">
          <section className="space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-semibold text-slate-900">Configured Logs</h2>
              <span className="rounded-full bg-slate-200 px-3 py-1 text-xs font-medium text-slate-700">
                {endpoints.filter((item) => item.enabled).length} enabled
              </span>
            </div>

            <div className="space-y-4">
              {endpoints.length === 0 && (
                <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-8 text-sm text-slate-500">
                  No logs shipper yet. Create one to ship logs to destinations.
                </div>
              )}

              {endpoints.map((endpoint) => {
                const plugin = plugins.find((item) => item.plugin === endpoint.plugin);
                const summary = visibleSummary(endpoint.config);

                return (
                  <article
                    key={endpoint.id}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
                  >
                    <div className="flex items-start justify-between gap-4">
                      <div className="min-w-0 space-y-2">
                        <div className="flex flex-wrap items-center gap-3">
                          <h3 className="text-base font-semibold text-slate-900">{endpoint.name}</h3>
                          <span
                            className={`rounded-full px-2.5 py-1 text-xs font-medium ${
                              endpoint.enabled
                                ? "bg-emerald-100 text-emerald-700"
                                : "bg-slate-200 text-slate-600"
                            }`}
                          >
                            {endpoint.enabled ? "Enabled" : "Disabled"}
                          </span>
                        </div>
                        <p className="text-sm text-slate-600">
                          {plugin?.displayName ?? endpoint.plugin}
                        </p>
                        {summary && <p className="break-all text-xs text-slate-500">{summary}</p>}
                      </div>

                      <div className="flex shrink-0 items-center gap-2">
                        <button
                          type="button"
                          onClick={() => startEdit(endpoint)}
                          className="rounded-lg border border-slate-200 p-2 text-slate-600 hover:bg-slate-100"
                          title="Edit output"
                        >
                          <Pencil size={16} />
                        </button>
                        <button
                          type="button"
                          onClick={() => onDelete(endpoint.id)}
                          className="rounded-lg border border-rose-200 p-2 text-rose-600 hover:bg-rose-50"
                          title="Delete output"
                        >
                          <Trash2 size={16} />
                        </button>
                      </div>
                    </div>
                  </article>
                );
              })}
            </div>
          </section>

          <section className="rounded-3xl border border-slate-200 bg-white p-6 shadow-sm">
            <div className="mb-5">
              <h2 className="text-lg font-semibold text-slate-900">
                {selectedId == null ? "Create Log" : "Update Log"}
              </h2>
              <p className="mt-1 text-sm text-slate-600">
                Select a plugin and adjust the values that should be sent to Destinations.
              </p>
            </div>

            <form onSubmit={onSubmit} className="space-y-4">
              <label className="block space-y-2">
                <span className="text-sm font-medium text-slate-700">Log Name</span>
                <input
                  value={form.name}
                  onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
                  className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                  placeholder="Production Loki"
                  required
                />
              </label>

              <label className="block space-y-2">
                <span className="text-sm font-medium text-slate-700">Log Type</span>
                <select
                  value={form.plugin}
                  onChange={(e) => setPlugin(e.target.value)}
                  className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                >
                  {plugins.map((plugin) => (
                    <option key={plugin.plugin} value={plugin.plugin}>
                      {plugin.displayName}
                    </option>
                  ))}
                </select>
              </label>

              <label className="flex items-center gap-3 rounded-2xl bg-slate-100 px-4 py-3 text-sm text-slate-700">
                <input
                  type="checkbox"
                  checked={form.enabled}
                  onChange={(e) => setForm((prev) => ({ ...prev, enabled: e.target.checked }))}
                />
                Log Shipper is enabled
              </label>

              <div className="grid gap-4 md:grid-cols-2">
                {selectedPlugin?.fields.map((field) => {
                  if (field.type === "boolean") {
                    return (
                      <label
                        key={field.key}
                        className="flex min-h-11 items-center gap-3 rounded-xl border border-slate-200 px-3 py-2 text-sm text-slate-700"
                      >
                        <input
                          type="checkbox"
                          checked={Boolean(form.config[field.key])}
                          onChange={(e) => setConfigValue(field, e.target.checked)}
                        />
                        {field.label}
                      </label>
                    );
                  }

                  if (field.type === "object" || field.type === "list") {
                    return (
                      <label key={field.key} className="block space-y-2 md:col-span-2">
                        <span className="text-sm font-medium text-slate-700">{field.label}</span>
                        <textarea
                          rows={5}
                          value={displayValue(field, form.config[field.key])}
                          onChange={(e) => setConfigValue(field, e.target.value)}
                          className="w-full rounded-xl border border-slate-300 px-3 py-2 font-mono text-xs outline-none focus:border-slate-900"
                        />
                      </label>
                    );
                  }

                  return (
                    <label key={field.key} className="block space-y-2">
                      <span className="text-sm font-medium text-slate-700">{field.label}</span>
                      <input
                        type={
                          field.type === "number"
                            ? "number"
                            : secretKeys.some((key) => field.key.toLowerCase().includes(key.toLowerCase()))
                              ? "password"
                              : "text"
                        }
                        value={displayValue(field, form.config[field.key])}
                        onChange={(e) => setConfigValue(field, e.target.value)}
                        className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                      />
                    </label>
                  );
                })}
              </div>

              {formError && (
                <div className="rounded-2xl bg-rose-50 px-4 py-3 text-sm text-rose-700">
                  {formError}
                </div>
              )}

              <div className="flex items-center gap-3 pt-2">
                <button
                  type="submit"
                  disabled={saving}
                  className="rounded-xl bg-slate-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-60"
                >
                  {saving ? "Saving..." : selectedId == null ? "Create Log Shipper" : "Save Changes"}
                </button>
                {selectedId != null && (
                  <button
                    type="button"
                    onClick={resetForm}
                    className="rounded-xl border border-slate-300 px-4 py-2 text-sm font-medium text-slate-700"
                  >
                    Cancel Edit
                  </button>
                )}
              </div>
            </form>
          </section>
        </div>
      </div>
    </div>
  );
}
