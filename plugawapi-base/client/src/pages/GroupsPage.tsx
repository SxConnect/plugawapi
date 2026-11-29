import { useEffect, useState } from "react";
import { apiGet, apiPost } from "@/lib/api";

export const GroupsPage = ({ sid }: { sid: string }) => {
  const [groups, setGroups] = useState<any[]>([]);
  const [name, setName] = useState("");
  const [participants, setParticipants] = useState("");

  const load = () => apiGet<{ groups: any[] }>(`/api/sessions/${sid}/groups`).then((r) => setGroups(r.groups || [])).catch(() => {});
  useEffect(() => { load(); }, [sid]);

  const create = async () => {
    if (!name.trim()) return;
    const parts = participants.split(",").map((s) => s.trim()).filter(Boolean);
    await apiPost(`/api/sessions/${sid}/groups`, { name, participants: parts });
    setName(""); setParticipants("");
    load();
  };

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-semibold">Grupos</h1>
      <div className="flex gap-2">
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Nome do grupo" className="bg-muted rounded px-2 py-1 text-sm flex-1" />
        <input value={participants} onChange={(e) => setParticipants(e.target.value)} placeholder="Participantes (vírgula)" className="bg-muted rounded px-2 py-1 text-sm flex-1" />
        <button onClick={create} className="px-3 py-1 bg-primary text-primary-foreground rounded text-sm">Criar</button>
      </div>
      <ul className="space-y-1">
        {groups.map((g, i) => (
          <li key={i} className="text-sm">{g.name || g.jid}</li>
        ))}
      </ul>
    </div>
  );
};
