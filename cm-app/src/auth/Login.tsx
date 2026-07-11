import { useState } from "react";
import { motion } from "framer-motion";
import { Mail, Lock, LogIn, Loader2 } from "lucide-react";
import { useAuth } from "./AuthProvider";
import { login } from "../lib/auth";
import { useSearchParams } from "react-router-dom";

export default function AuthCard() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [searchParams] = useSearchParams();
  const {setToken} = useAuth()
  const inviteToken = searchParams.get("inviteToken") ?? undefined;

  async function handleLogin() {
    setLoading(true);
    login(email, password, inviteToken).then((res)=>{
      const token = res.token;
      setToken(token);
    })
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-slate-950 to-slate-900">
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
        className="w-full max-w-md rounded-2xl bg-slate-900/80 p-8 shadow-xl border border-slate-800"
      >
        <h1 className="text-2xl font-semibold text-white mb-2">Welcome back</h1>
        <p className="text-slate-400 mb-6">Sign in to your account</p>

        <div className="space-y-4">
          <div className="relative">
            <Mail className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 h-5 w-5" />
            <input
              type="email"
              placeholder="Email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full rounded-xl bg-slate-800/60 pl-11 pr-4 py-3 text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>

          <div className="relative">
            <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 h-5 w-5" />
            <input
              type="password"
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full rounded-xl bg-slate-800/60 pl-11 pr-4 py-3 text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>

          <motion.button
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.97 }}
            onClick={handleLogin}
            disabled={loading}
            className="w-full mt-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 transition-colors py-3 text-white font-medium flex items-center justify-center gap-2 disabled:opacity-60"
          >
            {loading ? (
              <Loader2 className="animate-spin h-5 w-5" />
            ) : (
              <>
                <LogIn className="h-5 w-5" />
                Login
              </>
            )}
          </motion.button>
        </div>

        <div className="mt-6 text-center text-sm text-slate-400">
          Don’t have an account? <span className="text-indigo-400 cursor-pointer">Register</span>
        </div>
      </motion.div>
    </div>
  );
}
