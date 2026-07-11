import { useState, useEffect, useRef } from "react";
import { Eye, Trash2, Plus, ChevronDown, X } from "lucide-react";

export default function SecretFiles({files, setFiles, edit}) {
  
  const [showAddMenu, setShowAddMenu] = useState(false);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(null);
  const fileInputRef = useRef(null);


  const openFilePicker = () => {
    fileInputRef.current?.click();
  };

  const handleFiles = (event) => {
    const ufiles = event.target.files;
    if (!ufiles || ufiles.length === 0) return;

    console.log("Selected files:", ufiles);

    // Example: read first file
    let filename = ufiles[0].name;
    const reader = new FileReader();
    reader.onload = (e) => {
        
        //   console.log("File content:", e.target.result);
        let filesCopy = [...files];
        filesCopy.push({
            "filename": filename,
            "content": e.target?.result
        })
        setFiles(filesCopy);
        setShowAddMenu(false);

    };  
    reader.readAsText(ufiles[0]);

  };


  // Close modal on ESC
  useEffect(() => {
    const handleEsc = (e) => {
      if (e.key === "Escape") setIsModalOpen(false);
    };
    window.addEventListener("keydown", handleEsc);
    return () => window.removeEventListener("keydown", handleEsc);
  }, []);

  const addFile = () => {
    const newFiles = [...files, { filename: "", content: "" }];
    setFiles(newFiles);
    setActiveIndex(newFiles.length - 1);
    setIsModalOpen(true);
    setShowAddMenu(false);files
  };

  const updateFile = (index, key, value) => {
    const updated = [...files];
    updated[index][key] = value;
    setFiles(updated);
  };

  const removeFile = (index) => {
    setFiles(files.filter((_, i) => i !== index));
  };

  const openModal = (index) => {
    setActiveIndex(index);
    setIsModalOpen(true);
  };

  return (
    <div className="border rounded-md p-6 mt-3 bg-white relative">
      <div className="border rounded-md p-6 bg-white">
        {/* Header */}
        <h2 className="text-xl font-semibold text-gray-900">
          Secret Files
        </h2>
        <p className="text-sm text-gray-600 mt-1">
          Store plaintext files containing secret data (such as a <code>.env</code> file or a private key).
        </p>
        <p className="text-sm text-gray-600">
          Access during builds and at runtime from your app's root, or from{" "}
          <code>/etc/secrets/&lt;filename&gt;</code>.
        </p>

        <input
            ref={fileInputRef}
            type="file"
            className="hidden"
            onChange={handleFiles}
            disabled={!edit}
        />
        {/* Table */}
        <div className="mt-6 border rounded-md overflow-hidden">
          <div className="grid grid-cols-12 bg-gray-100 text-xs font-medium text-gray-600 uppercase px-4 py-3">
            <div className="col-span-3">Filename</div>
            <div className="col-span-8">Contents</div>
            <div className="col-span-1"></div>
          </div>

          {files.map((file, index) => (
            <div
              key={index}
              className="grid grid-cols-12 items-center border-t px-4 py-3 gap-4"
            >
              <div className="col-span-3">
                <input
                  type="text"
                  value={file.filename}
                  onChange={(e) =>
                    updateFile(index, "filename", e.target.value)
                  }
                  placeholder="filename"
                  disabled={!edit}
                  className="w-full border rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-black"
                />
              </div>

              <div className="col-span-8 relative">
                <input
                  type="password"
                  value={file.content}
                  readOnly
                  className="w-full border rounded-md px-3 py-2 text-sm pr-10 bg-gray-50"
                />
                <button
                    
                    disabled={!edit} 
                    onClick={() => openModal(index)}
                >
                  <Eye
                    className="w-4 h-4 text-gray-600 absolute right-3 top-1/2 -translate-y-1/2 cursor-pointer hover:text-black"
                  />

                </button>
                
              </div>

              <div className="col-span-1 flex justify-center">
                <Trash2
                  className="w-4 h-4 text-red-500 cursor-pointer hover:text-red-700"
                  onClick={() => removeFile(index)}
                />
              </div>
            </div>
          ))}
        </div>

        {/* Footer */}
        <div className="flex justify-between items-center mt-6">
          {/* Add Button */}
          <div className="relative">
            <button
              onClick={() => setShowAddMenu(!showAddMenu)}
              disabled={!edit}
              className="flex items-center gap-2 bg-black text-white px-4 py-2 rounded-md text-sm hover:bg-gray-900"
            >
              <Plus className="w-4 h-4" />
              Add
              <ChevronDown className="w-4 h-4" />
            </button>

            {showAddMenu && (
              <div className="absolute mt-2 w-48 bg-white border rounded-md shadow-md z-10">
                <button
                  disabled={!edit}
                  onClick={addFile}
                  className="w-full text-left px-4 py-2 text-sm hover:bg-gray-100"
                >
                  New secret file
                </button>
                <button 
                    disabled={!edit}
                    onClick={openFilePicker} 
                    className="w-full text-left px-4 py-2 text-sm hover:bg-gray-100"
                >
                  Upload files
                </button>
              </div>
            )}
          </div>

          {/* <div className="flex gap-3">
            <button className="px-4 py-2 border rounded-md text-sm hover:bg-gray-100">
              Cancel
            </button>
            <button className="px-4 py-2 bg-gray-900 text-white rounded-md text-sm hover:bg-black flex items-center gap-2">
              Save, rebuild, and deploy
              <ChevronDown className="w-4 h-4" />
            </button>
          </div> */}
        </div>
      </div>

      {/* ================= MODAL ================= */}
      {isModalOpen && activeIndex !== null && (
        <div className="fixed inset-0 z-50 flex items-center justify-center">
          {/* Overlay */}
          <div
            className="absolute inset-0 bg-black/40"
            onClick={() => setIsModalOpen(false)}
          />

          {/* Modal */}
          <div className="relative bg-white w-[800px] max-w-[95%] rounded-lg shadow-xl border">
            {/* Header */}
            <div className="flex justify-between items-center px-6 py-4 border-b">
              <h3 className="text-lg font-semibold">Secret file</h3>
              <X
                className="w-4 h-4 cursor-pointer text-gray-600 hover:text-black"
                onClick={() => setIsModalOpen(false)}
              />
            </div>

            {/* Body */}
            <div className="p-6">
              <label className="text-sm text-gray-700 block mb-2">
                Contents
              </label>
              <textarea
                value={files[activeIndex].content}
                onChange={(e) =>
                  updateFile(activeIndex, "content", e.target.value)
                }
                className="w-full h-72 border rounded-md p-4 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>

            {/* Footer */}
            <div className="px-6 py-4 border-t">
              <button
                onClick={() => setIsModalOpen(false)}
                className="bg-black text-white px-4 py-2 text-sm rounded-md hover:bg-gray-900"
              >
                Done
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}