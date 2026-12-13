import { useQuery } from "@tanstack/react-query";
import { api } from "@/api/client";

function StatusDot({ ok }: { ok: boolean }) {
  return (
    <span
      aria-hidden
      className={`inline-block size-2.5 rounded-full ${ok ? "bg-emerald-500" : "bg-slate-300"}`}
    />
  );
}

function ProviderCard({ name, configured }: { name: string; configured: boolean }) {
  return (
    <div className="flex items-center justify-between rounded-lg border border-slate-200 bg-white p-4">
      <div className="flex items-center gap-3">
        <StatusDot ok={configured} />
        <div>
          <p className="font-medium text-slate-900">{name}</p>
          <p className="text-sm text-slate-500">
            {configured ? "Client OAuth configuré" : "Client OAuth absent du fichier .env"}
          </p>
        </div>
      </div>
      <button
        type="button"
        disabled
        title="Disponible au jalon M1"
        className="rounded-md bg-slate-900 px-3 py-1.5 text-sm font-medium text-white disabled:cursor-not-allowed disabled:opacity-40"
      >
        Connecter
      </button>
    </div>
  );
}

export default function App() {
  const health = useQuery({ queryKey: ["health"], queryFn: api.health });

  return (
    <div className="min-h-screen bg-slate-50 text-slate-800">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-3xl items-center gap-3 px-6 py-4">
          <img src="/favicon.svg" alt="" className="size-7" />
          <h1 className="text-lg font-semibold text-slate-900">clean-mails</h1>
          {health.data && (
            <span className="ml-auto font-mono text-xs text-slate-400">{health.data.version}</span>
          )}
        </div>
      </header>

      <main className="mx-auto max-w-3xl space-y-8 px-6 py-10">
        <section>
          <h2 className="text-2xl font-semibold text-slate-900">Comptes</h2>
          <p className="mt-1 text-slate-500">
            Connectez une boîte mail pour analyser vos expéditeurs et vos newsletters.
          </p>
        </section>

        {health.isPending && <p className="text-slate-500">Connexion au serveur…</p>}

        {health.isError && (
          <p role="alert" className="rounded-lg border border-red-200 bg-red-50 p-4 text-red-700">
            Impossible de joindre le serveur : {health.error.message}
          </p>
        )}

        {health.data && (
          <>
            <section className="space-y-3">
              <ProviderCard name="Gmail" configured={health.data.providers.gmail} />
              <ProviderCard name="Outlook" configured={health.data.providers.outlook} />
            </section>

            <p className="flex items-center gap-2 text-sm text-slate-500">
              <StatusDot ok={health.data.database} />
              Base de données {health.data.database ? "opérationnelle" : "indisponible"}
            </p>
          </>
        )}
      </main>
    </div>
  );
}
