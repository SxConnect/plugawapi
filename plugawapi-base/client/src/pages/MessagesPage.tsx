import { useEffect, useState } from "react";
import { apiGet } from "@/lib/api";

export const MessagesPage = ({ sid }: { sid: string }) => {
  const [chats, setChats] = useState<any[]>([]);
  const [msgs, setMsgs] = useState<any[]>([]);
  const [selected, setSelected] = useState("");
  useEffect(() => {
    apiGet<{ chats: any[] }>(`/api/sessions/${sid}/chats`).then((r) => setChats(r.chats || [])).catch(() => {});
  }, [sid]);
  useEffect(() => {
    if (!selected) return;
    apiGet<{ messages: any[] }>(`/api/sessions/${sid}/chats/${encodeURIComponent(selected)}/messages`).then((r) => setMsgs(r.messages || [])).catch(() => {});
  }, [sid, selected]);
  return (
    <div className="grid grid-cols-3 gap-4 h-[70vh]">
      <div className="border rounded p-2 overflow-auto">
        {chats.map((c) => (
          <button key={c.jid} onClick={() => setSelected(c.jid)} className="block w-full text-left text-sm py-1 hover:underline">
            {c.jid}
          </button>
        ))}
      </div>
      <div className="col-span-2 border rounded p-2 overflow-auto">
        {msgs.map((m, i) => (
          <div key={i} className={`text-sm ${m.fromMe ? "text-right" : ""}`}>
            <span className="inline-block bg-muted rounded px-2 py-1 my-1">{m.content || "[media]"}</span>
          </div>
        ))}
      </div>
    </div>
  );
};
