import { motion } from "framer-motion";


export function Toast({ message, type }:{message: any, type: any}) {
    
    return (
        <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 10 }}
            className={`fixed bottom-6 right-6 px-4 py-3 rounded-xl text-sm shadow-lg ${
                type === "error" ? "bg-red-600" : "bg-emerald-600"
            } text-white`}
        >
        {message}
        </motion.div>
    );
}