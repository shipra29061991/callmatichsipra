import { useState, useEffect } from "react";
import { Key, User, Save, CheckCircle, AlertCircle, Pencil, ArrowLeft } from "lucide-react";
import { createPrivateKey, getPrivateKey, updatePrivateKey } from "../lib/settings";
import { useNavigate, useParams } from "react-router-dom";

export default function PrivatekeyPage() {
  
  const [username, setUsername] = useState("");
  const [rsaKey, setRsaKey] = useState("");
  const [savedCreds, setSavedCreds] = useState(null);
  const [isEditing, setIsEditing] = useState(true);
  const [saving, setSaving] = useState(false);
  const [status, setStatus] = useState(null);
  const [loading, setLoading] = useState(false);
  const [mode, setMode] = useState("text");
  const [file, setFile] = useState(null);


  const navigate = useNavigate();
  const { id } = useParams();

  useEffect(() => {
    if (id) {
      setLoading(true);
      getPrivateKey(id)
        .then((res: any) => {
          setUsername(res.username);
          setRsaKey(res.privateKey);
          setSavedCreds({
            username: res.username,
            rsaKey: res.privateKey
          });
          setIsEditing(false);
        })
        .catch((err: any) => {
          setStatus({ type: "error", message: "Failed to load private key" });
        })
        .finally(() => setLoading(false));
    }
  }, [id]);

  const saveGitCreds = () => {
    
    setSaving(true);
    if(mode=="text"){

      const savePromise = id 
      ? updatePrivateKey(id, { username, privateKey: rsaKey, privateKeyFile: undefined }, "text")
      : createPrivateKey({ username, privateKey: rsaKey, privateKeyFile: undefined }, "text");
    
      savePromise
      .then((res)=>{
        setStatus({ type: "success", message: "Credentials saved successfully" });
        navigate("/settings")
      })
      .catch((err: any) => {
        setStatus({ type: "error", message: "Failed to save credentials" });
      })
      .finally(()=>{
        setSaving(false)
      })
    }

    if(mode=="file"){

      const savePromise = id 
      ? updatePrivateKey(id, { username, privateKey: undefined, privateKeyFile: file }, "file")
      : createPrivateKey({ username, privateKey: undefined, privateKeyFile: file }, "file");
    
      savePromise
      .then((res)=>{
        setStatus({ type: "success", message: "Credentials saved successfully" });
        navigate("/settings")
      })
      .catch((err: any) => {
        setStatus({ type: "error", message: "Failed to save credentials" });
      })
      .finally(()=>{
        setSaving(false)
      })

    }
    
  };

  const startEdit = () => {
    setIsEditing(true);
    setStatus(null);
  };

  return (
    <div className="p-6 max-w-4xl mx-auto">
      <div className="mb-4">
        <button
          onClick={() => navigate(-1)}
          className="inline-flex items-center gap-2 text-sm text-gray-600 hover:text-gray-900"
        >
          <ArrowLeft className="w-4 h-4" />
          Back
        </button>
      </div>
      <h1 className="text-2xl font-semibold mb-6">Settings</h1>

      <div className="rounded-2xl border bg-white shadow-sm">
        <div className="p-6 space-y-6">
          <div className="flex items-start justify-between">
            <div className="flex items-start gap-3">
              <Key className="w-5 h-5 mt-1 text-gray-500" />
              <div>
                <h2 className="text-xl font-medium">Git Credentials</h2>
                <p className="text-sm text-gray-500 mt-1">
                  Configure SSH credentials used to access git repositories.
                </p>
              </div>
            </div>

            {!isEditing && (
              <button
                onClick={startEdit}
                className="inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm font-medium hover:bg-gray-50"
              >
                <Pencil className="w-4 h-4" /> Edit
              </button>
            )}
          </div>

          <div className="space-y-4">
            <div className="space-y-1">
              <label className="text-sm font-medium flex items-center gap-2">
                <User className="w-4 h-4 text-gray-500" /> Git Username
              </label>
              {isEditing ? (
                <input
                  type="text"
                  placeholder="e.g. abhinavkumar"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  className="w-full rounded-lg border px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
                />
              ) : (
                <div className="rounded-lg border px-3 py-2 text-sm bg-gray-50">
                  {savedCreds?.username}
                </div>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium flex items-center gap-2">
                <Key className="w-4 h-4 text-gray-500" /> RSA Private Key
              </label>
              <div className="flex gap-4">
                <button
                  onClick={() => setMode("text")}
                  className={`px-4 py-2 rounded-xl font-medium transition ${
                    mode === "text"
                      ? "bg-blue-600 text-white shadow"
                      : "bg-gray-100 hover:bg-gray-200"
                  }`}
                >
                  Text Input
                </button>

                <button
                  onClick={() => setMode("file")}
                  className={`px-4 py-2 rounded-xl font-medium transition ${
                    mode === "file"
                      ? "bg-blue-600 text-white shadow"
                      : "bg-gray-100 hover:bg-gray-200"
                  }`}
                >
                  Upload File
                </button>
              </div>
              {isEditing ? (
                 <div className="transition-all duration-300">
                    {mode === "text" ? (
                      <textarea
                        rows={10}
                        value={rsaKey}
                        onChange={(e) => setRsaKey(e.target.value)}
                        placeholder="-----BEGIN RSA PRIVATE KEY-----"
                        className="w-full h-40 p-4 border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
                      />
                    ) : (
                      <div className="flex flex-col items-center justify-center border-2 border-dashed border-gray-300 rounded-xl p-6 hover:border-blue-400 transition">
                        <input
                          type="file"
                          onChange={(e) => setFile(e.target.files[0])}
                          className="hidden"
                          id="fileUpload"
                        />
                        <label
                          htmlFor="fileUpload"
                          className="cursor-pointer text-blue-600 font-medium"
                        >
                          Click to upload a file
                        </label>

                        {file && (
                          <p className="mt-3 text-sm text-gray-600">
                            Selected: {file.name}
                          </p>
                        )}
                      </div>
                    )}
                  </div>
              ) : (
                <div className="rounded-lg border px-3 py-2 text-sm font-mono bg-gray-50 whitespace-pre-wrap">
                  {savedCreds?.rsaKey.replace(/.(?=.{4})/g, "•")}
                </div>
              )}
              <p className="text-xs text-gray-500">
                The key is stored securely and never exposed.
              </p>
            </div>
          </div>

          {status && (
            <div
              className={`flex items-center gap-2 text-sm ${
                status.type === "success" ? "text-green-600" : "text-red-600"
              }`}
            >
              {status.type === "success" ? (
                <CheckCircle className="w-4 h-4" />
              ) : (
                <AlertCircle className="w-4 h-4" />
              )}
              {status.message}
            </div>
          )}

          {isEditing && (
            <div className="flex justify-end gap-3">
              <button
                onClick={() => navigate(-1)}
                className="inline-flex items-center gap-2 rounded-lg border px-4 py-2 text-sm font-medium hover:bg-gray-50"
              >
                Cancel
              </button>
              <button
                onClick={saveGitCreds}
                disabled={saving}
                className="inline-flex items-center gap-2 rounded-lg bg-black px-4 py-2 text-sm font-medium text-white disabled:opacity-50"
              >
                <Save className="w-4 h-4" />
                {saving ? "Saving…" : "Save Credentials"}
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
