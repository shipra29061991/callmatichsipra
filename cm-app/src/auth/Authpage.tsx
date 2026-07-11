import  { useState } from 'react';
import { User, Lock, Eye, EyeOff, ArrowRight, ShieldCheck, Github, Terminal } from 'lucide-react';
import { login} from "../lib/auth"
import { useAuth } from './AuthProvider';
import Loader from '../components/Loader';
import { useNavigate } from 'react-router-dom';
import { REDIRECT_GITHUB_OAUTH } from '../lib/constants';

const ModernUsernameLogin = () => {
  
  const [showPassword, setShowPassword] = useState(false);
  const [username, setUsername] = useState("")
  const [password, setPassword] = useState("")
  const [loading, setLoading] = useState(false)

  const [appinit, setAppinit] = useState(false)
  const navigate = useNavigate()

  const {setToken} = useAuth()
  
  async function handleLogin() {
    setLoading(true);
    login(username, password).then((res)=>{
      const token = res.token;
      setToken(token);
      navigate("/")
    }).finally(()=>{
      setLoading(false)
    })
  }

  const handleGithubLogin = ()=>{
      window.location.href = `${REDIRECT_GITHUB_OAUTH}login`;
  }


  
  if(loading){
    return <Loader></Loader>
  }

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

        <div className="bg-white p-8 md:p-10 rounded-[32px] shadow-2xl shadow-slate-200/60 border border-slate-100 relative">
          <div className="text-center mb-10">
            <h1 className="text-2xl font-bold text-slate-900 tracking-tight">Welcome Back</h1>
            <p className="text-slate-500 mt-2 text-sm">Please enter your credentials to continue</p>
          </div>

          <form className="space-y-6" onSubmit={(e) => e.preventDefault()}>
            {/* Username Field */}
            <div className="space-y-2">
              <label className="text-[13px] font-semibold text-slate-700 ml-1 uppercase tracking-wider">
                Username
              </label>
              <div className="relative group">
                <div className="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                  <User size={18} className="text-slate-400 group-focus-within:text-indigo-600 transition-colors" />
                </div>
                <input
                  value={username}
                  onChange={(e)=>{setUsername(e.target.value)}}
                  type="text"
                  placeholder="johndoe_dev"
                  className="w-full pl-11 pr-4 py-3.5 bg-slate-50 border border-slate-200 rounded-2xl focus:outline-none focus:ring-4 focus:ring-indigo-500/10 focus:border-indigo-500 transition-all placeholder:text-slate-400 text-slate-900"
                />
              </div>
            </div>

            {/* Password Field */}
            <div className="space-y-2">
              <div className="flex justify-between items-center ml-1">
                <label className="text-[13px] font-semibold text-slate-700 uppercase tracking-wider">
                  Password
                </label>
                <a href="#" className="text-xs font-bold text-indigo-600 hover:text-indigo-700 transition-colors">
                  Forgot?
                </a>
              </div>
              <div className="relative group">
                <div className="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                  <Lock size={18} className="text-slate-400 group-focus-within:text-indigo-600 transition-colors" />
                </div>
                <input
                  value={password}
                  onChange={(e)=>{setPassword(e.target.value)}}
                  type={showPassword ? "text" : "password"}
                  placeholder="••••••••"
                  className="w-full pl-11 pr-12 py-3.5 bg-slate-50 border border-slate-200 rounded-2xl focus:outline-none focus:ring-4 focus:ring-indigo-500/10 focus:border-indigo-500 transition-all placeholder:text-slate-400 text-slate-900"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute right-4 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 transition-colors"
                >
                  {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>
            </div>
            {/* Submit Button */}
            <button 
              className="w-full bg-indigo-600 hover:bg-indigo-700 text-white py-4 rounded-2xl font-bold text-sm shadow-lg shadow-indigo-200 transition-all flex items-center justify-center gap-2 group active:scale-[0.98]"
              onClick={handleLogin}
            >
              Sign In to Account
              <ArrowRight size={18} className="group-hover:translate-x-1 transition-transform" />
            </button>
            <button
              className="w-full bg-gray-900 hover:bg-black text-white py-4 rounded-2xl font-bold text-sm shadow-lg shadow-gray-300 transition-all flex items-center justify-center gap-2 group active:scale-[0.98]"
              onClick={handleGithubLogin}
            >
              <Github size={18} />
              Continue with GitHub
              <ArrowRight
                size={18}
                className="group-hover:translate-x-1 transition-transform"
              />
            </button>


          </form>

          {/* Bottom Link */}
          <div className="mt-10 text-center">
            {appinit==false&&
              <p className="text-slate-500 text-sm">
                New here? <span className="text-indigo-600 font-bold hover:underline underline-offset-4">Use username:admin, password:admin</span>
              </p>
            }
            <p className="text-slate-500 text-sm mt-2">
              Don't have an account? <span className="text-indigo-600 font-bold hover:underline underline-offset-4 cursor-pointer" onClick={() => navigate('/signup')}>Sign up</span>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
};

export default ModernUsernameLogin;