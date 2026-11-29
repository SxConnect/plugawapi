import { useEffect, useState } from "react";
import { PlusCircle } from "lucide-react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { Button } from "@/components/ui/button";
import { Toaster } from "@/components/ui/sonner";
import { AppShell } from "@/components/layout/AppShell";
import { CallsPage } from "@/pages/CallsPage";
import { MessagesPage } from "@/pages/MessagesPage";
import { ContactsPage } from "@/pages/ContactsPage";
import { GroupsPage } from "@/pages/GroupsPage";
import { SettingsPage } from "@/pages/SettingsPage";
import { ApiTester } from "@/pages/ApiTester";
import { SessionPairing } from "@/components/domain/session/SessionPairing";
import { SessionHeader } from "@/components/domain/session/SessionHeader";
import { IncomingCallModal } from "@/components/domain/call/IncomingCallModal";
import { EmptyState } from "@/components/shared/EmptyState";
import { ensureSessionsWired, useSessions } from "@/stores/sessions";
import { ensureCallsWired } from "@/stores/calls";
import { useTheme } from "@/stores/theme";

export const App = () => {
  const sessions = useSessions((s) => s.sessions);
  const activeId = useSessions((s) => s.activeId);
  const theme = useTheme((s) => s.theme);

  useEffect(() => {
    ensureSessionsWired();
    ensureCallsWired();
  }, []);

  const [showTester, setShowTester] = useState(false);
  const [view, setView] = useState<"calls" | "messages" | "contacts" | "groups" | "settings">("calls");
  const active = sessions.find((s) => s.id === activeId) ?? null;

  return (
    <TooltipProvider delayDuration={200}>
      <div className="fixed bottom-4 right-4 z-50"><Button onClick={() => setShowTester(!showTester)} size="sm">{showTester ? 'Fechar Tester' : 'API Tester'}</Button></div>
      <AppShell>
        {sessions.length > 0 && active && (
          <div className="mb-4 flex gap-2">
            {(["calls","messages","contacts","groups","settings"] as const).map((v) => (
              <button key={v} onClick={() => setView(v)} className={`px-3 py-1 text-sm rounded ${view===v ? "bg-primary text-primary-foreground" : "bg-muted"}`}>{v}</button>
            ))}
          </div>
        )}
        {sessions.length === 0 ? (
          <EmptyState
            icon={<PlusCircle className="h-6 w-6" />}
            title="No accounts yet"
            description="Create your first WhatsApp account from the sidebar to start calling."
          />
        ) : showTester ? (
          <ApiTester />
        ) : active ? (
          <div className="space-y-6">
            <SessionHeader session={active} />
            {active.paired ? (view === "calls" ? <CallsPage sid={active.id} /> : view === "messages" ? <MessagesPage sid={active.id} /> : view === "contacts" ? <ContactsPage sid={active.id} /> : view === "groups" ? <GroupsPage sid={active.id} /> : <SettingsPage />) : <SessionPairing session={active} />}
          </div>
        ) : (
          <EmptyState title="Select an account" description="Choose an account from the sidebar." />
        )}
      </AppShell>
      <IncomingCallModal />
      <Toaster theme={theme} position="top-right" richColors closeButton />
    </TooltipProvider>
  );
};
