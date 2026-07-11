import React, { useState } from "react";

const OPERATORS = ["AND", "OR"];

function createItem(text = "") {
  return { id: crypto.randomUUID(), text };
}

export default function KVExpressionInput({labels, setLabels}) {
  const [items, setItems] = useState([createItem("")]);
  const [ops, setOps] = useState([]);

  function updateItem(index, text) {
    setItems((prev) => {
      const copy = [...prev];
      copy[index] = { ...copy[index], text };

      // ensure trailing empty token
      const last = copy[copy.length - 1];
      if (last.text !== "") {
        copy.push(createItem(""));
      }

      return copy;
    });

    setOps((prev) => {
      const needed = Math.max(items.length - 1, 0);
      const copy = [...prev];

      while (copy.length < needed) copy.push("AND");
      while (copy.length > needed) copy.pop();

      return copy;
    });
  }

  function updateOp(i, value) {
    setOps((prev) => {
      const copy = [...prev];
      copy[i] = value;
      return copy;
    });
  }

  return (
    <div className="flex flex-wrap items-center gap-2 p-3 border rounded-lg bg-white focus-within:ring-2 ring-blue-500">
      {items.map((item, i) => {
        const isLast = i === items.length - 1;

        return (
          <React.Fragment key={item.id}>
            <KeyValueToken
              value={item.text}
              onChange={(v) => updateItem(i, v)}
            />

            {/* {!isLast && (
              <select
                value={ops[i] || "AND"}
                onChange={(e) => updateOp(i, e.target.value)}
                className="px-2 py-1 text-sm border rounded-md bg-gray-50 hover:bg-gray-100 focus:outline-none"
              >
                {OPERATORS.map((o) => (
                  <option key={o}>{o}</option>
                ))}
              </select>
            )} */}
          </React.Fragment>
        );
      })}
    </div>
  );
}

function KeyValueToken({ value, onChange }) {

 

 const handleInput = ()=>{
    
 }

 
  return (
    <span
      contentEditable
      suppressContentEditableWarning
      onInput={handleInput}
      className="
        min-w-[90px]
        px-2 py-1
        text-sm
        border
        rounded-md
        bg-gray-50
        focus:bg-white
        outline-none
        border-gray-300
        hover:border-gray-400
      "
    >
      {value}
    </span>
  );
}