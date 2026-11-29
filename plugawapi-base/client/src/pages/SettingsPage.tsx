import { useEffect, useState } from "react";
import { apiGet, apiPost } from "@/lib/api";

export const SettingsPage = () => {
  const [webhook, setWebhook] = useState("");
  const [saved, setSaved] = useState("");

  useEffect(() => {
    apiGet<{ webhook: string }>("/api/webhook").then((r) => setWebhook(r.webhook || "")).catch(() => {});
  }, []);

  const save = async () => {
    try {
      await apiPost("/api/webhook", { url: webhook });
      setSaved("Salvo!");
    } catch (e: any) {
      setSaved("Erro: " + e.message);
    }
  };

  return (
    <div className="space-y-4 max-w-xl">
      <h1 className="text-xl font-semibold">Configurações</h1>
      <div>
        <label className="text-sm">Webhook URL</label>
        <input value={webhook} onChange={(e) => setWebhook(e.target.value)} className="w-full bg-muted rounded px-2 py-1 text-sm mt-1" placeholder="https://example.com/hook" />
      </div>
      <button onClick={save} className="px-3 py-2 rounded bg-primary text-primary-foreground text-sm">Salvar</button>
      {saved && <div className="text-sm text-muted-foreground">{saved}</div>}
      <div className="text-xs text-muted-foreground mt-4">
        Sessões, QR code e chamadas são gerenciados na barra lateral.
      </div>
    </div>
  );
};
