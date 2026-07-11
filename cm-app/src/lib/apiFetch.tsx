import { API_BASE } from "./constants";

/**
 * NOTE:
 * We dispatch a global CustomEvent so apiFetch
 * does NOT depend directly on React hooks.
 */
function emitApiError(message: string) {
  window.dispatchEvent(
    new CustomEvent("api:error", {
      detail: message,
    })
  );
}

function logout(){
  window.dispatchEvent(
    new CustomEvent("app:logout",{

    })
  )
}


function refreshToken(){
  window.dispatchEvent(
    new CustomEvent("app:refreshtoken",{

    })
  )
}

const isISODate = (value: any) =>
  typeof value === "string" &&
  /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$/.test(value);

export const convertDates = (obj: any): any => {
  if (Array.isArray(obj)) {
    return obj.map(convertDates);
  }

  if (obj && typeof obj === "object") {
    Object.keys(obj).forEach((key) => {
      if (isISODate(obj[key])) {
        obj[`${key}__obj`] = obj[key]
        obj[key] = new Date(obj[key]).toLocaleString();
      } else {
        obj[key] = convertDates(obj[key]);
      }
    });
  }

  return obj;
};



export async function apiFetch(
  path: string,
  { headers = {}, ...options }: RequestInit = {}
) {
  const token = localStorage.getItem("token");

  const contentType = headers['Content-Type'];
  
  let res;

  if(contentType=="multipart/form-data"){

    const formData = new FormData();
    Object.keys(options.body).map((key)=>{
      formData.append(key, options.body[key])
    })

    res = await fetch(`${API_BASE}${path}`,{
        method: options.method,
        body: formData,
        headers:{
          ...(token ? { Authorization: token } : {})    
        }
      }
    );

  }else{

    res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: token } : {}),
      ...headers,
    },
  });

  }

  // 🔐 Auto logout
  if (res.status === 401) {

    localStorage.removeItem("token");
    window.location.href = "/login";
    logout()
    throw new Error("Unauthorized");
  }

  const refreshedToken = res.headers.get("X-Refreshed-Token");
  if (refreshedToken) {
    localStorage.setItem("token", refreshedToken);
    refreshToken()
  }

  // ❌ Handle API errors from Gin
  if (!res.ok) {
    let message = "Something went wrong";

    try {
      const data = await res.json();
      if (data?.error) {
        message = data.error;
      }
    } catch {
      // ignore json parse error
    }

    emitApiError(message);
    throw new Error(message);
  }

  if (res.status === 204) {
    return null;
  }

  const contentLength = res.headers.get("Content-Length");
  if (contentLength === "0") {
    return null;
  }

  const contentTypeHeader = res.headers.get("Content-Type") || "";
  if (!contentTypeHeader.includes("application/json")) {
    return null;
  }

  let resp = await res.json()

  return convertDates(resp);
}
