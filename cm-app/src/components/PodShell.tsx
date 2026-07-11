import { useEffect, useRef } from "react";
import { useParams } from "react-router-dom";
import { Terminal } from "xterm";
import { FitAddon } from "xterm-addon-fit";
import "xterm/css/xterm.css";
import { SHELL_WEBSOCKET } from "../lib/constants";

// interface PodTerminalProps {
//   wsUrl: string; // ws://host/ws/pod?namespace=...&pod=...
// }

export default function PodTerminal() {
  const terminalRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const fitAddonRef = useRef<FitAddon | null>(null);
  const socketRef = useRef<WebSocket | null>(null);

  const {id} = useParams()

  useEffect(() => {
    if (!terminalRef.current) return;

    if (id==undefined) return;

    // Initialize terminal
    const term = new Terminal({
      cursorBlink: true,
      fontSize: 13,
      scrollback: 1000,
      convertEol: true,
    });

    const fitAddon = new FitAddon();
    term.loadAddon(fitAddon);

    term.open(terminalRef.current);
    fitAddon.fit();

    termRef.current = term;
    fitAddonRef.current = fitAddon;

    // Connect WebSocket
    const token = localStorage.getItem("token")
    const wsUrl = `${SHELL_WEBSOCKET}?serviceid=${id}&token=${token}`
    const ws = new WebSocket(wsUrl);
    ws.binaryType = "arraybuffer";
    socketRef.current = ws;

    ws.onopen = () => {
      term.writeln("\x1b[32mConnected to pod\x1b[0m");
    };

    ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        term.write(new Uint8Array(event.data));
      } else {
        term.write(event.data);
      }
    };

    ws.onerror = () => {
      term.writeln("\r\n\x1b[31mWebSocket error\x1b[0m");
    };

    ws.onclose = () => {
      term.writeln("\r\n\x1b[33mDisconnected\x1b[0m");
    };

    // Terminal → WebSocket (stdin)
    term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(data);
      }
    });

    // Resize handling
    const handleResize = () => {
      fitAddon.fit();
      const cols = term.cols;
      const rows = term.rows;

      if (ws.readyState === WebSocket.OPEN) {
        ws.send(
          JSON.stringify({
            type: "resize",
            cols,
            rows,
          })
        );
      }
    };

    window.addEventListener("resize", handleResize);

    return () => {
      window.removeEventListener("resize", handleResize);
      ws.close();
      term.dispose();
    };
  }, [id]);

  return (
    <div
      ref={terminalRef}
      style={{
        width: "100%",
        height: "100%",
        background: "#000",
      }}
    />
  );
}
