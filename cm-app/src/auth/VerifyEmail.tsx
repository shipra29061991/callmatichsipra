import { useState, useEffect, useRef } from "react";
import { motion } from "framer-motion";
import { Mail, CheckCircle, XCircle, Loader2, ShieldCheck, Terminal } from "lucide-react";
import { useAuth } from "./AuthProvider";
import { verifyEmail } from "../lib/auth";
import { useNavigate, useSearchParams } from "react-router-dom";

export default function VerifyEmail() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState(false);
  const { setToken } = useAuth();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  const verificationCalled = useRef(false)

  useEffect(() => {
    const token = searchParams.get("token");

    if (!token) {
      setError("No verification token provided");
      setLoading(false);
      return;
    }

    if(!verificationCalled.current){
      verificationCalled.current = true;
      verifyEmail(token)
      .then((res) => {
        setToken(res.token);
        setSuccess(true);
        setTimeout(() => {
          navigate("/");
        }, 2000);
      })
      .catch((err) => {
        setError(err.message);
      })
      .finally(() => {
        setLoading(false);
      });

    }
    
  }, [searchParams, setToken, navigate]);

  return (
    <div className="min-h-screen bg-[#f8fafc] flex items-center justify-center p-4">
      {/* Background Decorative Elements */}
      <div className="fixed inset-0 overflow-hidden pointer-events-none">
        <div className="absolute -top-[10%] -left-[10%] w-[40%] h-[40%] rounded-full bg-indigo-50/50 blur-3xl" />
        <div className="absolute -bottom-[10%] -right-[10%] w-[40%] h-[40%] rounded-full bg-blue-50/50 blur-3xl" />
      </div>

      <div className="w-full max-w-[440px] relative">
        {/* Logo/Icon */}
        <div className="flex justify-center mb-8">
          <div className="w-12 h-12 bg-indigo-600 rounded-2xl flex items-center justify-center shadow-xl shadow-indigo-200 rotate-3 hover:rotate-0 transition-transform duration-300">
            <Terminal className="w-4 h-4 text-white" strokeWidth={2.5} />
            {/* <ShieldCheck className="text-white" size={28} /> */}
          </div>
        </div>

        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5 }}
          className="bg-white p-8 md:p-10 rounded-[32px] shadow-2xl shadow-slate-200/60 border border-slate-100 relative text-center"
        >
          <div className="text-center mb-10">
            <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Verify Your Email</h1>
            <p className="text-slate-500 mt-2 text-sm">We're verifying your email address</p>
          </div>

          {loading && (
            <div className="flex flex-col items-center space-y-4">
              <Loader2 className="animate-spin h-12 w-12 text-indigo-600" />
              <p className="text-slate-600">Verifying your email...</p>
            </div>
          )}

          {error && (
            <div className="flex flex-col items-center space-y-4">
              <XCircle className="h-12 w-12 text-red-500" />
              <p className="text-red-600 font-medium">{error}</p>
              <button
                onClick={() => navigate('/signup')}
                className="mt-4 px-6 py-2 bg-indigo-600 text-white rounded-lg hover:bg-indigo-700 transition-colors"
              >
                Try Again
              </button>
            </div>
          )}

          {success && (
            <div className="flex flex-col items-center space-y-4">
              <CheckCircle className="h-12 w-12 text-green-500" />
              <p className="text-green-600 font-medium">Email verified successfully!</p>
              <p className="text-slate-500 text-sm">Redirecting to dashboard...</p>
            </div>
          )}
        </motion.div>
      </div>
    </div>
  );
}