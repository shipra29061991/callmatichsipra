import { useState, createContext, useContext, useEffect } from "react";


type AuthContextValue = {
  token: string | null;
  setToken: (token: string) => void;
  logout: () => void;
  profile: string|null;
};

const AuthContext = createContext<AuthContextValue|undefined>(undefined);


export function AuthProvider({ children }:{children: any}) {
    
    const [token, setToken] = useState(() => localStorage.getItem("token"));
    const [profile, setProfile] = useState(null);


    useEffect(() => {
        if (token) localStorage.setItem("token", token);
        else localStorage.removeItem("token");
    }, [token]);


    // async function fetchMe(jwt: String|undefined) {
    //     const res = await fetch("http://localhost:8000/me", {
    //     headers: { Authorization: jwt },
    // });
    // if (!res.ok) return logout();
    // const data = await res.json();
    // setProfile(data);
    // }


    function logout() {
        setToken(null);
        setProfile(null);
    }


    // useEffect(() => {
    //     if (token) fetchMe(token);
    // }, [token]);



    return (
        <AuthContext.Provider value={{ token, setToken, profile, logout }}>
            {children}
        </AuthContext.Provider>
    );
}

export function useAuth() {
   const ctx = useContext(AuthContext);

    if (!ctx) {
        throw new Error("useAuth must be used within AuthProvider");
    }

    return ctx;
}