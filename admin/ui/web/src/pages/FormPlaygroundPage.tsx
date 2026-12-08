import { useState } from "react";
import { Clock, FormInput, Palette } from "lucide-react";

import AdminLayout from "../components/layout/AdminLayout";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Checkbox } from "../components/ui/checkbox";
import { Input } from "../components/ui/input";
import { Switch } from "../components/ui/switch";

const LABEL_CLS =
  "block text-micro uppercase text-muted-foreground";

export default function FormPlaygroundPage() {
  const [notificationsEnabled, setNotificationsEnabled] = useState(true);
  const [switchOn, setSwitchOn] = useState(true);
  const [status, setStatus] = useState("draft");
  // eslint-disable-next-line no-restricted-syntax -- native color input requires a hex value
  const [color, setColor] = useState("#6366f1");
  const [timeValue, setTimeValue] = useState("09:30");

  return (
    <AdminLayout>
      <div className="space-y-6">
        <div className="space-y-2">
          <h1 className="font-display text-title text-foreground">
            Form Playground
          </h1>
          <p className="text-body text-muted-foreground">
            A reference page for switches, time fields, and custom inputs used in
            create/edit experiences.
          </p>
        </div>

        <div className="grid gap-6 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-lead">
                <FormInput className="h-4 w-4 text-primary" aria-hidden />
                Primary inputs
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <label htmlFor="playground-title" className={LABEL_CLS}>
                  Title
                </label>
                <Input id="playground-title" placeholder="Campaign name" />
              </div>
              <div className="space-y-2">
                <label htmlFor="playground-email" className={LABEL_CLS}>
                  Email
                </label>
                <Input
                  id="playground-email"
                  type="email"
                  placeholder="team@gosaz.dev"
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="playground-status" className={LABEL_CLS}>
                  Status
                </label>
                <select
                  id="playground-status"
                  className="flex h-9 w-full rounded border border-border-strong bg-surface-2 px-3 py-1.5 text-body text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/20 focus-visible:border-primary"
                  value={status}
                  onChange={(e) => setStatus(e.target.value)}
                >
                  <option value="draft">Draft</option>
                  <option value="active">Active</option>
                  <option value="paused">Paused</option>
                </select>
              </div>
              <div className="flex items-center gap-3 rounded border border-border bg-surface-1 p-3">
                <Checkbox
                  id="playground-notifications"
                  checked={notificationsEnabled}
                  onCheckedChange={setNotificationsEnabled}
                />
                <label
                  htmlFor="playground-notifications"
                  className="text-body font-medium text-foreground cursor-pointer select-none"
                >
                  Enable notifications
                </label>
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-lead">
                <Clock className="h-4 w-4 text-primary" aria-hidden />
                Toggles &amp; time
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between gap-3 rounded border border-border bg-surface-1 p-3">
                <div>
                  <label
                    id="playground-auto-publish-label"
                    htmlFor="playground-auto-publish"
                    className="block text-body font-semibold text-foreground cursor-pointer"
                  >
                    Auto-publish
                  </label>
                  <p className="text-meta text-muted-foreground">
                    Launch automatically when schedule is met.
                  </p>
                </div>
                <Switch
                  id="playground-auto-publish"
                  aria-labelledby="playground-auto-publish-label"
                  checked={switchOn}
                  onCheckedChange={setSwitchOn}
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="playground-schedule-time" className={LABEL_CLS}>
                  Schedule time
                </label>
                <Input
                  id="playground-schedule-time"
                  type="time"
                  value={timeValue}
                  onChange={(e) => setTimeValue(e.target.value)}
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-2">
                <label htmlFor="playground-datetime" className={LABEL_CLS}>
                  Date &amp; time
                </label>
                <Input
                  id="playground-datetime"
                  type="datetime-local"
                  step="1"
                  className="font-mono tabular-nums"
                />
              </div>
            </CardContent>
          </Card>

          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-lead">
                <Palette className="h-4 w-4 text-primary" aria-hidden />
                Custom fields
              </CardTitle>
            </CardHeader>
            <CardContent className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <label htmlFor="playground-accent-color" className={LABEL_CLS}>
                  Accent color
                </label>
                <div className="flex items-center gap-3">
                  <Input
                    id="playground-accent-color"
                    type="color"
                    value={color}
                    onChange={(e) => setColor(e.target.value)}
                    className="h-9 w-16 p-1"
                  />
                  <Input
                    aria-label="Accent color hex value"
                    value={color}
                    readOnly
                    className="font-mono"
                  />
                </div>
              </div>
              <div className="space-y-2">
                <label htmlFor="playground-budget" className={LABEL_CLS}>
                  Budget
                </label>
                <Input
                  id="playground-budget"
                  type="number"
                  placeholder="5000"
                  className="font-mono tabular-nums"
                />
              </div>
              <div className="space-y-2 md:col-span-2">
                <label htmlFor="playground-notes" className={LABEL_CLS}>
                  Notes
                </label>
                <textarea
                  id="playground-notes"
                  className="flex min-h-[120px] w-full rounded border border-border-strong bg-surface-2 px-3 py-2 text-body text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/20 focus-visible:border-primary"
                  placeholder="Add context for your team..."
                />
              </div>
              <div className="flex flex-wrap gap-2 md:col-span-2">
                <Button type="button">Primary</Button>
                <Button type="button" variant="secondary">
                  Secondary
                </Button>
                <Button type="button" variant="outline">
                  Outline
                </Button>
                <Button type="button" variant="ghost">
                  Ghost
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </AdminLayout>
  );
}
