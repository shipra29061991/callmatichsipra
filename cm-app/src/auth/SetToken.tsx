import { useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "./AuthProvider";

const AuthCallback = () => {
  const navigate = useNavigate();

  const {setToken} = useAuth()

  useEffect(() => {
    // 1. Read token from query string
    const queryParams = new URLSearchParams(window.location.search);
    let token = queryParams.get("token");
    const error = queryParams.get("error");

    // Handle OAuth login errors
    if (error === "user_not_found") {
      navigate("/signup", { replace: true });
      return;
    }

    // 2. Fallback: read token from hash fragment
    if (!token && window.location.hash) {
      const hashParams = new URLSearchParams(
        window.location.hash.replace("#", "")
      );
      token = hashParams.get("token");
    }

    // 3. Store token
    if (token) {
      localStorage.setItem("token", token);
      setToken(token)
      // Optional: store login timestamp
      localStorage.setItem("auth_token_set_at", new Date().toISOString());
    }

    // 4. Clean URL (remove token from address bar)
    window.history.replaceState({}, document.title, window.location.pathname);

    // 5. Redirect user
    navigate("/", { replace: true });
  }, [navigate]);

  return (
    <div style={{ padding: "2rem", textAlign: "center" }}>
      <h3>Signing you in…</h3>
    </div>
  );
};

export default AuthCallback;
