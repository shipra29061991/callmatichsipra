import { useCallback, useEffect, useRef } from "react"

export default function SearchBar({

}){

    const editorRef = useRef(null)

    const autocompleteRef = useRef(null)

    const KEY_OPTIONS = ["status","service","region","env","version"]
    const VALUE_OPTIONS = {
                            status:["success","failed","running"],
                            service:["auth","payments","search"],
                            region:["us-east","eu-west","ap-south"],
                            env:["prod","staging","dev"]
                          }
    function createPair(key="",value=""){
        const span = document.createElement("span")
        span.className="pair flex items-center bg-gray-100 px-2 py-1 rounded text-sm"
        span.contentEditable = "true";
        
        if(value!=""){
            span.innerHTML = `
            <span class="key outline-none" contenteditable>${key}:</span>
            <span class="value outline-none" contenteditable>"${value}"</span>
        `
        }

        if(key.endsWith(":")){
            span.innerHTML = `
            <span class="key outline-none" contenteditable>${key}:</span>
            <span class="value outline-none" contenteditable>"${value}"</span>
        `
        }
        
        editorRef.current.appendChild(span)
    }

    function getCaretElement(){
        const sel = window.getSelection()
        if(!sel.rangeCount) return null
        return sel.anchorNode.parentElement
    }

    const onKeyup = (e)=>{
        const el=getCaretElement()
        if(!el) return

        if(el.classList.contains("key")){
            const value=el.textContent.toLowerCase()

            const matches=KEY_OPTIONS.filter(k=>k.startsWith(value))
            if(matches.length) showAutocomplete(matches,el)
        }

        if(el.classList.contains("value")){
            const key=el.closest(".pair").querySelector(".key").textContent
            const value=el.textContent.replace(/"/g,"")

            const options=VALUE_OPTIONS[key]||[]
            const matches=options.filter(v=>v.startsWith(value))

            if(matches.length) showAutocomplete(matches,el)
        }
    }

    const onKeyDown = (e)=>{
        if(e.key===" "){

            const el=getCaretElement()

            if(!el || !el.classList.contains("value")) return

            const text=el.textContent

            if(!text.endsWith('"')) return

            const pairs=[...editorRef.current.querySelectorAll(".pair")]

            const hasEmpty=pairs.some(p=>{
                const k=p.querySelector(".key").textContent.trim()
                const v=p.querySelector(".value").textContent.replace(/"/g,"").trim()
                return !k && !v
            })

            if(!hasEmpty){

                e.preventDefault()
                createPair()
                const last=editorRef.current.querySelector(".pair:last-child .key")
                const range=document.createRange()
                const sel=window.getSelection()
                range.selectNodeContents(last)
                range.collapse(false)
                sel.removeAllRanges()
                sel.addRange(range)
                last.focus()
                
            }
        }


    }


    const setEditorRef = useCallback((node)=>{

        if(node&&editorRef.current==null){
            node.addEventListener("keyup", onKeyup)
            node.addEventListener("keydown",onKeyDown)
            editorRef.current = node
            createPair()
        }


    },[])

    const setAutocompleteRef = useCallback((node)=>{

        if(node){

            autocompleteRef.current = node
        }

    },[])

    useEffect(()=>{
        document.addEventListener("click",e=>{
            if(autocompleteRef.current!=null){
                if(!autocompleteRef.current.contains(e.target)){
                    autocompleteRef.current.classList.add("hidden")
                }
            }
            
        })
    },[])

    function showAutocomplete(options,target){

        autocompleteRef.current.innerHTML=""

        options.forEach(opt=>{
            const li=document.createElement("li")
            li.textContent=opt
            li.className="px-3 py-2 hover:bg-gray-100 cursor-pointer"

            li.onclick=()=>{
                target.textContent=opt
                autocompleteRef.current.classList.add("hidden")
                target.focus()
            }

            autocompleteRef.current.appendChild(li)
        })

        const rect=target.getBoundingClientRect()

        autocompleteRef.current.style.left=rect.left+"px"
        autocompleteRef.current.style.top=(rect.bottom+window.scrollY)+"px"
        autocompleteRef.current.classList.remove("hidden")

    }

    return (
        <div>
            <div
                id="editor"
                contentEditable
                ref={setEditorRef}
                className="flex flex-wrap p-1 gap-2 bg-white border rounded-lg focus:outline-none min-h-[30px]"
            ></div>
            <ul
                id="autocomplete"
                ref={setAutocompleteRef}
                className="hidden absolute mt-1 w-64 bg-white border rounded shadow"
            ></ul>
        </div>
    )

}