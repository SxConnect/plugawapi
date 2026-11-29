import { useEffect, useState } from "react";
import { apiGet, apiPost } from "@/lib/api";

export const MessagesPage = ({ sid }: { sid: string }) => {
  const [chats, setChats] = useState<any[]>([]);
  const [msgs, setMsgs] = useState<any[]>([]);
  const [selected, setSelected] = useState("");
  const [text, setText] = useState("");

  const loadChats = () => apiGet<{ chats: any[] }>(`/api/sessions/${sid}/chats`).then((r) => setChats(r.chats || [])).catch(() => {});
  useEffect(() => { loadChats(); }, [sid]);

  useEffect(() => {
    if (!selected) return;
    apiGet<{ messages: any[] }>(`/api/sessions/${sid}/chats/${encodeURIComponent(selected)}/messages`).then((r) => setMsgs(r.messages || [])).catch(() => {});
  }, [sid, selected]);

  const send = async () => {
    if (!text.trim()) return;
    await apiPost(`/api/sessions/${sid}/messages`, { to: selected, message: text });
    setText("");
    loadChats();
  };

  const sendMedia = async (file: File) => {
    const fd = new FormData();
    fd.append("file", file);
    fd.append("to", selected);
    fd.append("type", "image");
    await fetch(`/api/sessions/${sid}/media-upload`, { method: "POST", body: fd });
    loadChats();
  };

  return (
    <div className="grid grid-cols-3 gap-4 h-[70vh]">
      <div className="border rounded p-2 overflow-auto">
        {chats.map((c) => (
          <button key={c.jid} onClick={() => setSelected(c.jid)} className="block w-full text-left text-sm py-1 hover:underline">
            {c.jid}
          </button>
        ))}
      </div>
      <div className="col-span-2 border rounded p-2 flex flex-col">
        <div className="flex-1 overflow-auto">
          {msgs.map((m, i) => (
            <div key={i} className={`text-sm ${m.fromMe ? "text-right" : ""}`}>
              <span className="inline-block bg-muted rounded px-2 py-1 my-1">{m.content || "[media]"}</span>
            </div>
          ))}
        </div>
        <div className="flex gap-2 mt-2">
          <input value={text} onChange={(e) => setText(e.target.value)} className="flex-1 bg-muted rounded px-2 py-1 text-sm" placeholder="Mensagem" />
          <label className="px-2 py-1 bg-muted rounded cursor-pointer text-sm">
            📎
            <input type="file" hidden onChange={(e) => e.target.files?.[0] && sendMedia(e.target.files[0])} />
          </label>
          <button onClick={send} className="px-3 py-1 bg-primary text-primary-foreground rounded text-sm">Enviar</button>
        </div>
      </div>
    </div>
  );
};
