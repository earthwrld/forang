"use client";

// report-cover-card.tsx — reportsealfaceneed素configuration（machineconstruct署name/secretlevel/documentationeditnumberfrontsuffix），
// exist settings（report.cover_org / report.cover_classification / report.cover_prefix）。
import * as React from "react";

import { FileTextIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";

export function ReportCoverCard() {
  const [values, setValues] = React.useState<Record<string, string>>({
    org: "",
    classification: "insidedepartment资料",
    prefix: "FORANG",
  });
  const [saving, setSaving] = React.useState(false);

  React.useEffect(() => {
    api
      .settings()
      .then((s) => {
        setValues({
          org: s.report_cover_org ?? "",
          classification: s.report_cover_classification || "insidedepartment资料",
          prefix: s.report_cover_prefix || "FORANG",
        });
      })
      .catch(() => undefined);
  }, []);

  const save = () => {
    setSaving(true);
    api
      .setSettings({
        report_cover_org: values.org,
        report_cover_classification: values.classification,
        report_cover_prefix: values.prefix,
      })
      .then(() => toast.success("reportsealfaceconfigurationalreadysave（belowsecondarygeneratereporttake effect）"))
      .catch((e) => toast.error(e.message))
      .finally(() => setSaving(false));
  };

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2"><FileTextIcon className="size-4" /> reportsealface</CardTitle>
        <CardDescription>
          Word / Markdown reportsealfaceofmachineconstruct署name、secretlevelanddocumentationeditnumberfrontsuffix。delivercustomerfrontbyneedmodify，default FORANG insidedepartment资料。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="grid gap-3 sm:grid-cols-3">
          <div>
            <Label className="text-xs">machineconstruct署name（© row）</Label>
            <Input
              className="mt-1"
              value={values.org}
              onChange={(e) => setValues((v) => ({ ...v, org: e.target.value }))}
              placeholder="FORANG selfmainpenetration testingplatform"
            />
          </div>
          <div>
            <Label className="text-xs">secretlevel</Label>
            <Input
              className="mt-1"
              value={values.classification}
              onChange={(e) => setValues((v) => ({ ...v, classification: e.target.value }))}
              placeholder="insidedepartment资料"
            />
          </div>
          <div>
            <Label className="text-xs">documentationeditnumberfrontsuffix</Label>
            <Input
              className="mt-1"
              value={values.prefix}
              onChange={(e) => setValues((v) => ({ ...v, prefix: e.target.value }))}
              placeholder="FORANG"
            />
          </div>
        </div>
        <Button size="sm" onClick={save} disabled={saving}>
          {saving ? "savein…" : "savesealfaceconfiguration"}
        </Button>
      </CardContent>
    </Card>
  );
}
