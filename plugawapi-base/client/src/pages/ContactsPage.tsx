import { useEffect, useState } from "react";
import { apiGet } from "@/lib/api";

export const ContactsPage = ({ sid }: { sid: string }) => {
  const [contacts, setContacts] = useState<any[]>([]);
  useEffect(() => {
    apiGet<{ contacts: any[] }>(`/api/sessions/${sid}/contacts`).then((r) => setContacts(r.contacts || [])).catch(() => {});
  }, [sid]);
  return (
    <div className="overflow-auto max-h-[70vh]">
      <table className="w-full text-sm">
        <thead><tr><th className="text-left p-2">Nome</th><th className="text-left p-2">JID</th></tr></thead>
        <tbody>
          {contacts.map((c, i) => (
            <tr key={i} className="border-t"><td className="p-2">{c.name || "—"}</td><td className="p-2 text-muted-foreground">{c.jid}</td></tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
