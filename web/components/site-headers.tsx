"use client";
import { Plus, ShieldCheck, Trash2 } from "lucide-react";
import { useEffect, useState } from "react";

import { Button, Card, CardBody, CardHeader, ErrorBox, Input } from "@/components/ui";
import { api } from "@/lib/api";
import { keys, useAction, useSiteHeaders } from "@/lib/hooks";
import { useT } from "@/lib/i18n";
import type { Domain, SiteHeader, SiteHeaders } from "@/lib/types";

/** Response headers of a website, edited by administrators. */
export function SiteHeadersCard({ d }: { d: Domain }) {
  const { t } = useT();
  const { data } = useSiteHeaders(d.id);
  const [rows, setRows] = useState<SiteHeader[]>([]);
  useEffect(() => {
    if (data) setRows(data.headers);
  }, [data]);
  const save = useAction((headers: SiteHeader[]) => api.put<SiteHeaders>(`/domains/${d.id}/headers`, { headers }), {
    success: t("Response headers saved"),
    invalidate: [keys.siteHeaders(d.id)],
  });
  if (!data) return null;

  const set = (i: number, h: Partial<SiteHeader>) => setRows((rs) => rs.map((r, j) => (j === i ? { ...r, ...h } : r)));
  const missing = data.recommended.filter((rec) => !rows.some((r) => r.name.trim().toLowerCase() === rec.name.toLowerCase()));
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate(rows.filter((r) => r.name.trim() !== "" || r.value.trim() !== ""));
      }}
    >
      <Card>
        <CardHeader
          title={t("Response headers")}
          description={t(
            "Sent with every answer of this website and its aliases, replacing any the website itself sends. X-Content-Type-Options and Referrer-Policy are already sent for every website.",
          )}
          action={
            missing.length > 0 && (
              <Button type="button" size="sm" variant="outline" onClick={() => setRows((rs) => [...rs, ...missing])}>
                <ShieldCheck /> {t("Add recommended")}
              </Button>
            )
          }
        />
        <CardBody className="space-y-3">
          {rows.length === 0 ? (
            <p className="text-sm text-muted-foreground">{t("No headers of its own.")}</p>
          ) : (
            rows.map((r, i) => (
              <div key={i} className="grid gap-2 sm:grid-cols-[16rem_1fr_auto] sm:items-center">
                <Input
                  className="font-mono"
                  aria-label={t("Header name")}
                  placeholder="X-Frame-Options"
                  value={r.name}
                  onChange={(e) => set(i, { name: e.target.value })}
                />
                <Input
                  className="font-mono"
                  aria-label={t("Value")}
                  placeholder="DENY"
                  value={r.value}
                  onChange={(e) => set(i, { value: e.target.value })}
                />
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  aria-label={t("Remove header")}
                  onClick={() => setRows((rs) => rs.filter((_, j) => j !== i))}
                >
                  <Trash2 />
                </Button>
              </div>
            ))
          )}
          <ErrorBox error={save.error} />
          <div className="flex flex-wrap justify-between gap-2">
            <Button type="button" variant="outline" onClick={() => setRows((rs) => [...rs, { name: "", value: "" }])}>
              <Plus /> {t("Add header")}
            </Button>
            <Button type="submit" loading={save.isPending}>
              {t("Save headers")}
            </Button>
          </div>
        </CardBody>
      </Card>
    </form>
  );
}
