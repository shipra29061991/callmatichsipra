import { useEffect } from "react";
import { useToast } from "./ToastContext";

export default function ApiErrorListener() {
  const { showToast } = useToast();

  useEffect(() => {
    const handler = (e: any) => {
      showToast(e.detail, "error");
    };

    window.addEventListener("api:error", handler);
    return () => window.removeEventListener("api:error", handler);
  }, [showToast]);

  return null;
}
