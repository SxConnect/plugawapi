import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";


export const ApiTester = () => {
  const [method, setMethod] = useState("GET");
  const [path, setPath] = useState("/api/sessions");
  const [body, setBody] = useState("");
  const [response, setResponse] = useState("");
  const [loading, setLoading] = useState(false);

  const run = async () => {
    setLoading(true);
    try {
      const opts: RequestInit = { method, headers: { "Content-Type": "application/json" } };
      if (body.trim() && method !== "GET") opts.body = body;
      const r = await fetch(path.startsWith("http") ? path : window.location.origin + path, opts);
      const text = await r.text();
      setResponse(`Status: ${r.status}\n\n${text}`);
    } catch (e: any) {
      setResponse(`Error: ${e.message}`);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-4 p-4">
      <h1 className="text-xl font-semibold">API Tester</h1>
      <div className="flex gap-2">
        <select value={method} onChange={(e) => setMethod(e.target.value)} className="bg-muted rounded px-2 py-1">
          <option>GET</option>
          <option>POST</option>
          <option>PUT</option>
          <option>DELETE</option>
        </select>
        <Input value={path} onChange={(e) => setPath(e.target.value)} placeholder="/api/sessions" className="flex-1" />
        <Button onClick={run} disabled={loading}>{loading ? "..." : "Enviar"}</Button>
      </div>
      {method !== "GET" && (
        <textarea value={body} onChange={(e) => setBody(e.target.value)} placeholder='{"name":"test"}' rows={6} className="w-full bg-muted rounded p-2 text-sm font-mono" />
      )}
      <pre className="bg-muted p-3 rounded text-xs overflow-auto max-h-96 whitespace-pre-wrap">{response || "Resposta aparecerá aqui..."}</pre>
    </div>
  );
};
