import { useEffect, useMemo, useState, type FormEvent } from "react";
import { Bell, Pencil, Plus, Trash2 } from "lucide-react";
import type {
  CreateNotificationDestinationRequest,
  NotificationAppDescriptor,
  NotificationDestination,
} from "../models/notifications";
import {
  createNotificationDestination,
  deleteNotificationDestination,
  listNotificationApps,
  listNotificationDestinations,
  updateNotificationDestination,
} from "../lib/notifications";

const TOP_LEVEL_FIELDS = new Set(["webhookUrl", "authUsername", "authToken"]);

const FIELD_LABELS: Record<string, string> = {
  recipientEmails: "Recipient Emails",
  webhookUrl: "Webhook URL",
  authUsername: "Auth Username",
  authToken: "Auth Token",
  stream: "Stream",
  topic: "Topic",
  roomId: "Room ID",
};

type FormState = {
  app: string;
  name: string;
  enabled: boolean;
  webhookUrl: string;
  authUsername: string;
  authToken: string;
  recipientEmails: string;
  config: Record<string, string>;
};

const initialFormState: FormState = {
  app: "",
  name: "",
  enabled: true,
  webhookUrl: "",
  authUsername: "",
  authToken: "",
  recipientEmails: "",
  config: {},
};

export default function NotificationChannelsPage() {
  const [apps, setApps] = useState<NotificationAppDescriptor[]>([]);
  const [destinations, setDestinations] = useState<NotificationDestination[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [form, setForm] = useState<FormState>(initialFormState);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  const selectedApp = useMemo(
    () => apps.find((item) => item.app === form.app) ?? null,
    [apps, form.app]
  );

  useEffect(() => {
    Promise.all([listNotificationApps(), listNotificationDestinations()])
      .then(([appsResp, destinationsResp]) => {
        setApps(appsResp);
        setDestinations(destinationsResp);
        if (appsResp.length > 0) {
          setForm((prev) => ({
            ...prev,
            app: prev.app || appsResp[0].app,
          }));
        }
      })
      .finally(() => setLoading(false));
  }, []);

  const reloadDestinations = async () => {
    const next = await listNotificationDestinations();
    setDestinations(next);
  };

  const resetForm = () => {
    setSelectedId(null);
    setForm({
      ...initialFormState,
      app: apps[0]?.app ?? "",
    });
  };

  const startEdit = (destination: NotificationDestination) => {
    const config = destination.config ?? {};
    setSelectedId(destination.id);
    setForm({
      app: destination.app,
      name: destination.name,
      enabled: destination.enabled,
      webhookUrl: destination.webhookUrl ?? "",
      authUsername: destination.authUsername ?? "",
      authToken: "",
      recipientEmails: Array.isArray(config.recipientEmails)
        ? config.recipientEmails.join(", ")
        : "",
      config: Object.fromEntries(
        Object.entries(config)
          .filter(([key]) => key !== "recipientEmails")
          .map(([key, value]) => [key, value == null ? "" : String(value)])
      ),
    });
  };

  const onSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);

    const payload: CreateNotificationDestinationRequest = {
      app: form.app,
      name: form.name,
      enabled: form.enabled,
      webhookUrl: form.webhookUrl || undefined,
      authUsername: form.authUsername || undefined,
      authToken: form.authToken || undefined,
      config: {
        ...form.config,
      },
    };

    if (selectedApp?.app === "email") {
      payload.config = {
        ...payload.config,
        recipientEmails: form.recipientEmails
          .split(/[\n,;]+/)
          .map((item) => item.trim())
          .filter(Boolean),
      };
    }

    try {
      if (selectedId == null) {
        await createNotificationDestination(payload);
      } else {
        await updateNotificationDestination(selectedId, payload);
      }
      await reloadDestinations();
      resetForm();
    } finally {
      setSaving(false);
    }
  };

  const onDelete = async (id: number) => {
    setSaving(true);
    try {
      await deleteNotificationDestination(id);
      await reloadDestinations();
      if (selectedId === id) {
        resetForm();
      }
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div className="p-8">Loading notification channels...</div>;
  }

  return (
    <div className="min-h-screen bg-slate-50 p-8">
      <div className="mx-auto max-w-7xl space-y-8">
        <section className="rounded-3xl border border-slate-200 bg-white p-8 shadow-sm">
          <div className="flex items-start justify-between gap-6">
            <div className="space-y-3">
              <div className="inline-flex items-center gap-2 rounded-full bg-amber-100 px-3 py-1 text-xs font-semibold uppercase tracking-[0.2em] text-amber-800">
                <Bell size={14} />
                Service Status Notifications
              </div>
              <h1 className="text-3xl font-semibold text-slate-900">Notification Channels</h1>
              <p className="max-w-2xl text-sm text-slate-600">
                Send service status events to email or chat tools. Active channels are used automatically when new service events are recorded.
              </p>
            </div>
            <button
              type="button"
              onClick={resetForm}
              className="inline-flex items-center gap-2 rounded-xl bg-slate-900 px-4 py-2 text-sm font-medium text-white"
            >
              <Plus size={16} />
              New Channel
            </button>
          </div>
        </section>

        <div className="grid gap-8 lg:grid-cols-[1.2fr_0.8fr]">
          <section className="space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-semibold text-slate-900">Active Channels</h2>
              <span className="rounded-full bg-slate-200 px-3 py-1 text-xs font-medium text-slate-700">
                {destinations.filter((item) => item.enabled).length} enabled
              </span>
            </div>

            <div className="space-y-4">
              {destinations.length === 0 && (
                <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-8 text-sm text-slate-500">
                  No notification channels yet. Create one to start sending service status events.
                </div>
              )}

              {destinations.map((destination) => (
                <article
                  key={destination.id}
                  className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
                >
                  <div className="flex items-start justify-between gap-4">
                    <div className="space-y-2">
                      <div className="flex items-center gap-3">
                        <h3 className="text-base font-semibold text-slate-900">{destination.name}</h3>
                        <span
                          className={`rounded-full px-2.5 py-1 text-xs font-medium ${
                            destination.enabled
                              ? "bg-emerald-100 text-emerald-700"
                              : "bg-slate-200 text-slate-600"
                          }`}
                        >
                          {destination.enabled ? "Enabled" : "Disabled"}
                        </span>
                      </div>
                      <p className="text-sm capitalize text-slate-600">
                        {destination.app.replaceAll("_", " ")}
                      </p>
                      {destination.webhookUrl && (
                        <p className="break-all text-xs text-slate-500">{destination.webhookUrl}</p>
                      )}
                      {Array.isArray(destination.config?.recipientEmails) && (
                        <p className="text-xs text-slate-500">
                          {destination.config.recipientEmails.join(", ")}
                        </p>
                      )}
                    </div>

                    <div className="flex items-center gap-2">
                      <button
                        type="button"
                        onClick={() => startEdit(destination)}
                        className="rounded-lg border border-slate-200 p-2 text-slate-600 hover:bg-slate-100"
                      >
                        <Pencil size={16} />
                      </button>
                      <button
                        type="button"
                        onClick={() => onDelete(destination.id)}
                        className="rounded-lg border border-rose-200 p-2 text-rose-600 hover:bg-rose-50"
                      >
                        <Trash2 size={16} />
                      </button>
                    </div>
                  </div>
                </article>
              ))}
            </div>
          </section>

          <section className="rounded-3xl border border-slate-200 bg-white p-6 shadow-sm">
            <div className="mb-5">
              <h2 className="text-lg font-semibold text-slate-900">
                {selectedId == null ? "Create Channel" : "Update Channel"}
              </h2>
              <p className="mt-1 text-sm text-slate-600">
                Choose a destination and provide the webhook or email inputs it needs.
              </p>
            </div>

            <form onSubmit={onSubmit} className="space-y-4">
              <label className="block space-y-2">
                <span className="text-sm font-medium text-slate-700">Channel Name</span>
                <input
                  value={form.name}
                  onChange={(e) => setForm((prev) => ({ ...prev, name: e.target.value }))}
                  className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                  placeholder="Production Slack Alerts"
                  required
                />
              </label>

              <label className="block space-y-2">
                <span className="text-sm font-medium text-slate-700">Destination App</span>
                <select
                  value={form.app}
                  onChange={(e) =>
                    setForm((prev) => ({
                      ...prev,
                      app: e.target.value,
                      webhookUrl: "",
                      authUsername: "",
                      authToken: "",
                      recipientEmails: "",
                      config: {},
                    }))
                  }
                  className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                >
                  {apps.map((app) => (
                    <option key={app.app} value={app.app}>
                      {app.displayName}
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
                Channel is enabled
              </label>

              {selectedApp?.fields.map((field) => {
                if (field === "recipientEmails") {
                  return (
                    <label key={field} className="block space-y-2">
                      <span className="text-sm font-medium text-slate-700">{FIELD_LABELS[field]}</span>
                      <textarea
                        rows={4}
                        value={form.recipientEmails}
                        onChange={(e) =>
                          setForm((prev) => ({ ...prev, recipientEmails: e.target.value }))
                        }
                        className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                        placeholder="alice@example.com, bob@example.com"
                      />
                    </label>
                  );
                }

                if (TOP_LEVEL_FIELDS.has(field)) {
                  return (
                    <label key={field} className="block space-y-2">
                      <span className="text-sm font-medium text-slate-700">{FIELD_LABELS[field] ?? field}</span>
                      <input
                        type={field === "authToken" ? "password" : "text"}
                        value={form[field as keyof FormState] as string}
                        onChange={(e) =>
                          setForm((prev) => ({ ...prev, [field]: e.target.value }))
                        }
                        className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                      />
                    </label>
                  );
                }

                return (
                  <label key={field} className="block space-y-2">
                    <span className="text-sm font-medium text-slate-700">{FIELD_LABELS[field] ?? field}</span>
                    <input
                      value={form.config[field] ?? ""}
                      onChange={(e) =>
                        setForm((prev) => ({
                          ...prev,
                          config: { ...prev.config, [field]: e.target.value },
                        }))
                      }
                      className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm outline-none focus:border-slate-900"
                    />
                  </label>
                );
              })}

              {selectedApp?.notes && (
                <div className="rounded-2xl bg-amber-50 px-4 py-3 text-sm text-amber-900">
                  {selectedApp.notes}
                </div>
              )}

              <div className="flex items-center gap-3 pt-2">
                <button
                  type="submit"
                  disabled={saving}
                  className="rounded-xl bg-slate-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-60"
                >
                  {saving ? "Saving..." : selectedId == null ? "Create Channel" : "Save Changes"}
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
