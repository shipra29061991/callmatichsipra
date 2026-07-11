import { useEffect, useRef, useState } from "react";
import ProviderList from "../components/ProviderList";

const SECTIONS = [
  { id: "credentials", label: "Credentials"}
];

export default function SettingsPage() {
  const [active, setActive] = useState("general");
  const [contentAtEdge, setContentAtEdge] = useState<"top" | "bottom" | null>(null);

  const sectionRefs = useRef<Record<string, HTMLElement | null>>({});
  const sidebarRef = useRef<HTMLDivElement | null>(null);
  const contentRef = useRef<HTMLDivElement | null>(null);
  const sidebarItemRefs = useRef<Record<string, HTMLButtonElement | null>>({});

  /* -----------------------------
     MAIN CONTENT SCROLL SPY
  ------------------------------ */
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) => {
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            setActive(entry.target.id);
          }
        });
      },
      { root: contentRef.current, rootMargin: "-40% 0px -55% 0px" }
    );

    SECTIONS.forEach(({ id }) => {
      const el = sectionRefs.current[id];
      if (el) observer.observe(el);
    });

    return () => observer.disconnect();
  }, []);

  /* -----------------------------
     DETECT CONTENT SCROLL LIMIT
  ------------------------------ */
  useEffect(() => {
    const el = contentRef.current;
    if (!el) return;

    const onScroll = () => {
      if (el.scrollTop === 0) {
        setContentAtEdge("top");
      } else if (
        el.scrollTop + el.clientHeight >=
        el.scrollHeight - 1
      ) {
        setContentAtEdge("bottom");
      } else {
        setContentAtEdge(null);
      }
    };

    el.addEventListener("scroll", onScroll);
    onScroll();

    return () => el.removeEventListener("scroll", onScroll);
  }, []);

  /* -----------------------------
     SIDEBAR AUTO-SCROLL
     (only when content stops)
  ------------------------------ */
  useEffect(() => {
    if (!contentAtEdge) return;

    const sidebar = sidebarRef.current;
    const item = sidebarItemRefs.current[active];
    if (!sidebar || !item) return;

    const itemRect = item.getBoundingClientRect();
    const sidebarRect = sidebar.getBoundingClientRect();

    const isAbove = itemRect.top < sidebarRect.top;
    const isBelow = itemRect.bottom > sidebarRect.bottom;

    if (
      (contentAtEdge === "top" && isAbove) ||
      (contentAtEdge === "bottom" && isBelow)
    ) {
      item.scrollIntoView({
        behavior: "smooth",
        block: "nearest",
      });
    }
  }, [active, contentAtEdge]);

  /* -----------------------------
     CLICK HANDLER
  ------------------------------ */
  const onSidebarClick = (id: string) => {
    sectionRefs.current[id]?.scrollIntoView({
      behavior: "smooth",
      block: "start",
    });

    sidebarItemRefs.current[id]?.scrollIntoView({
      behavior: "smooth",
      block: "center",
    });
  };

  return (
    <div className="flex h-screen">
      {/* Sidebar */}
      <aside
        ref={sidebarRef}
        className="w-64 border-r bg-white sticky top-0 h-screen overflow-y-auto"
      >
        <nav className="p-4 space-y-1">
          {SECTIONS.map((s) => (
            <button
              key={s.id}
              ref={(el) => (sidebarItemRefs.current[s.id] = el)}
              onClick={() => onSidebarClick(s.id)}
              className={`w-full text-left px-3 py-2 rounded-md text-sm
                ${
                  active === s.id
                    ? "bg-purple-100 text-purple-700 font-medium"
                    : "text-gray-600 hover:bg-gray-100"
                }`}
            >
              {s.label}
            </button>
          ))}
        </nav>
      </aside>

      {/* Content */}
      <main
        ref={contentRef}
        className="flex-1 overflow-y-auto p-8 space-y-16"
      >
        {SECTIONS.map(({ id, label }) => (
          <section
            key={id}
            id={id}
            ref={(el) => (sectionRefs.current[id] = el)}
            className="scroll-mt-24"
          >
            <h2 className="text-xl font-semibold mb-4">{label}</h2>
            {id === "general"&&
                <SectionPlaceholder></SectionPlaceholder>
            }
            {id === "credentials" &&
                <ProviderList>

                </ProviderList>

            }
          </section>
        ))}
      </main>
    </div>
  );
}



function SectionPlaceholder() {
  return (
    <div className="rounded-lg border bg-white p-6 space-y-4">
      <div className="h-4 w-1/3 bg-gray-200 rounded" />
      <div className="h-4 w-1/2 bg-gray-200 rounded" />
      <div className="h-4 w-1/4 bg-gray-200 rounded" />
    </div>
  );
}
