import {API_BASE, LOGIN_BASE} from "./constants";

export const getInit = async ()=>{
    const res = await fetch(`${API_BASE}/init`);
    return res.json();
}

export const login = async(username:any, password: any, inviteToken?: string)=>{
    const res = await fetch(`${LOGIN_BASE}/login`, {
        "method": "POST",
        body: JSON.stringify({
            email: username,
            password: password,
            inviteToken: inviteToken
        })
    })

    return res.json()
}

// Initiate signup process (sends verification email)
export const signup = async(email: any, password: any, inviteToken?: string)=>{
    const res = await fetch(`${LOGIN_BASE}/signup`, {
        "method": "POST",
        body: JSON.stringify({
            email: email,
            password: password,
            inviteToken: inviteToken
        })
    })

    if (!res.ok) {
        const error = await res.json();
        throw new Error(error.error || "Signup failed");
    }

    return res.json();
}

// Verify email and create account
export const verifyEmail = async(token: string)=>{
    const res = await fetch(`${LOGIN_BASE}/verify-email`, {
        "method": "POST",
        body: JSON.stringify({
            token: token
        })
    })

    if (!res.ok) {
        const error = await res.json();
        throw new Error(error.error || "Verification failed");
    }

    return res.json();
}
