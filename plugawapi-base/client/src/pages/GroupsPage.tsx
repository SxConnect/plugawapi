import { useEffect, useState } from "react";
import { apiGet } from "@/lib/api";

export const GroupsPage = ({ sid }: { sid: string }) => {
  const [groups, setGroups] = useState<any[]>([]);
  useEffect(() => {
    apiGet<{ groups: any[] }>(`/api/sessions/${sid}/groups`).then((r) => setGroups(r.groups || [])).catch(() => {});
  }, [sid]);
  return (
    <ul className="space-y-1">
      {groups.map((g, i) => (
        <li key={i} className="text-sm">{g.name || g.jid}</li>
      ))}
    </ul>
  );
};
