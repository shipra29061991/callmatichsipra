import { useEffect, useState } from "react";
import { deletePrivateKeyApi, listPrivateKeys } from "../lib/settings";
import { NavLink, useNavigate } from "react-router-dom";


export default function PrivateKeyList() {
  const [usernames, setUsernames] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const navigate = useNavigate()

  // const handleAdd = () => {
  //   // placeholder: open add modal / navigate
  //   console.log("Add new private key");
  // };

  const handleEdit = (id: string) => {
    // placeholder: open edit modal / navigate
    navigate(`/private-key/${id}`)
    console.log("Edit private key for:", id);

  };

  const handleDelete = (id: string)=>{
    setLoading(true)
    deletePrivateKeyApi(id).then(()=>{
      listPrivateKeys().then((res)=>{
        setUsernames(res);
      }).finally(()=>{
        setLoading(false)
      })
    })
  }

  useEffect(() => {
    const fetchUsernames = async () => {
      try {
        setLoading(true);
        const res = await listPrivateKeys();
        setUsernames(res);
      } catch (err: any) {
        setError(err.message ?? "Something went wrong");
      } finally {
        setLoading(false);
      }
    };

    fetchUsernames();
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center py-6">
        <span className="text-sm text-gray-500">Loading keys...</span>
      </div>
    );
  }

  if (error) {
    return (
      <div className="py-4 text-sm text-red-600">
        {error}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-gray-900">
          Private Keys
        </h2>
        <NavLink to={"/private-key/"}>
            <button
                className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800"
            >
                Add
            </button>

        </NavLink>
        
      </div>

      {/* Empty state */}
      {usernames.length === 0 ? (
        <div className="rounded-lg border border-dashed border-gray-300 bg-gray-50 py-8 text-center text-sm text-gray-500">
          No private keys found
        </div>
      ) : (
        <div className="rounded-lg border border-gray-200 bg-white">
          <ul className="divide-y divide-gray-200">
            {usernames.map((username) => (
              <li
                key={username.username}
                className="flex items-center justify-between px-4 py-3 hover:bg-gray-50"
              >
                <span className="font-medium text-gray-900">
                  {username.username}
                </span>

                <div>
                  <button
                    onClick={() => handleEdit(username.id)}
                    className="rounded-md border border-gray-300 mr-2 px-3 py-1 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    Edit
                  </button>

                  <button
                    onClick={() => handleDelete(username.id)}
                    className="rounded-md border border-gray-300 px-3 py-1 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    Delete
                  </button>
                </div>
                
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
