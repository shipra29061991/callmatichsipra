import { X } from "lucide-react";
import { useToast } from "./ToastContext";

export default function ToastContainer() {
  const { toasts, removeToast } = useToast();

  return (
    <div className="fixed top-5 right-5 z-50 space-y-3">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`
            flex items-start gap-3
            min-w-[320px] max-w-[420px]
            rounded-xl p-4 shadow-lg
            animate-slide-in
            ${
              toast.type === "error"
                ? "bg-red-600 text-white"
                : toast.type === "success"
                ? "bg-green-600 text-white"
                : "bg-gray-800 text-white"
            }
          `}
        >
          <div className="flex-1 text-sm font-medium">
            {toast.message}
          </div>

          <button
            onClick={() => removeToast(toast.id)}
            className="opacity-80 hover:opacity-100"
          >
            <X size={16} />
          </button>
        </div>
      ))}
    </div>
  );
}
