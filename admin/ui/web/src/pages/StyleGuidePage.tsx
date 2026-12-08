import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Checkbox } from "@/components/ui/checkbox";
import { PageHeader } from "@/components/ui/page-header";
import { StatusBadge } from "@/components/ui/status-badge";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

export default function StyleGuidePage() {
  return (
    <div className="mx-auto max-w-5xl space-y-8 pb-20">
      <PageHeader
        eyebrow="Design system"
        title="Style Guide"
        description="A showcase of the UI components and design system used in Gosaz Admin."
      />

      {/* Colors */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Colors</h2>
        <div className="grid grid-cols-2 gap-4 md:grid-cols-4 lg:grid-cols-6">
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg border border-border-subtle bg-surface-1" />
            <p className="text-body font-medium text-foreground">Surface 1</p>
          </div>
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg border border-border-subtle bg-surface-2" />
            <p className="text-body font-medium text-foreground">Surface 2</p>
          </div>
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg border border-border-subtle bg-surface-sunken" />
            <p className="text-body font-medium text-foreground">Sunken</p>
          </div>
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg bg-primary" />
            <p className="text-body font-medium text-foreground">Primary</p>
          </div>
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg border border-success/20 bg-success-surface" />
            <p className="text-body font-medium text-foreground">Success</p>
          </div>
          <div className="space-y-1.5">
            <div className="h-20 w-full rounded-lg border border-danger/20 bg-danger-surface" />
            <p className="text-body font-medium text-foreground">Danger</p>
          </div>
        </div>
      </section>

      {/* Typography */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Typography</h2>
        <Card>
          <CardContent className="space-y-4 p-canvas">
            <div>
              <p className="font-display text-display text-foreground">
                Display Heading
              </p>
              <p className="font-mono text-meta text-muted-foreground">
                text-display
              </p>
            </div>
            <div>
              <p className="font-display text-title text-foreground">
                Page Title
              </p>
              <p className="font-mono text-meta text-muted-foreground">
                text-title
              </p>
            </div>
            <div>
              <p className="text-lead text-foreground">Section Lead</p>
              <p className="font-mono text-meta text-muted-foreground">
                text-lead
              </p>
            </div>
            <div>
              <p className="text-body text-foreground">
                The operator console prioritizes clarity, dense tabular alignment,
                and quiet surfaces.
              </p>
              <p className="font-mono text-meta text-muted-foreground">
                text-body
              </p>
            </div>
          </CardContent>
        </Card>
      </section>

      {/* Buttons */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Buttons</h2>
        <Card>
          <CardContent className="p-canvas">
            <div className="flex flex-wrap gap-3">
              <Button>Default</Button>
              <Button variant="secondary">Secondary</Button>
              <Button variant="destructive">Destructive</Button>
              <Button variant="outline">Outline</Button>
              <Button variant="ghost">Ghost</Button>
              <Button variant="link">Link</Button>
            </div>
            <div className="mt-4 flex flex-wrap items-center gap-3">
              <Button size="sm">Small</Button>
              <Button size="default">Default</Button>
              <Button size="lg">Large</Button>
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger asChild>
                    <Button size="icon" aria-label="Create item">
                      <Plus className="h-4 w-4" aria-hidden />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>Create item</TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>
          </CardContent>
        </Card>
      </section>

      {/* Form Elements */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Form Elements</h2>
        <Card>
          <CardContent className="max-w-md space-y-4 p-canvas">
            <div className="space-y-2">
              <label
                htmlFor="styleguide-email"
                className="text-body font-medium leading-none text-foreground"
              >
                Email
              </label>
              <Input
                id="styleguide-email"
                type="email"
                placeholder="operator@example.com"
              />
            </div>
            <div className="flex items-center space-x-2">
              <Checkbox id="styleguide-terms" />
              <label
                htmlFor="styleguide-terms"
                className="text-body font-medium leading-none text-foreground"
              >
                Accept terms and conditions
              </label>
            </div>
          </CardContent>
        </Card>
      </section>

      {/* Cards */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Cards</h2>
        <div className="grid gap-4 md:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Default Card</CardTitle>
              <CardDescription>
                Separated by a hairline border on surface-2.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-body text-muted-foreground">Card Content</p>
            </CardContent>
            <CardFooter>
              <p className="text-meta text-subtle-foreground">Card Footer</p>
            </CardFooter>
          </Card>
          <Card className="bg-surface-sunken">
            <CardHeader>
              <CardTitle>Status Badges</CardTitle>
              <CardDescription>
                Semantic state tones without decorative primary fills.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-wrap gap-2">
              <StatusBadge tone="neutral">Neutral</StatusBadge>
              <StatusBadge tone="success">Active</StatusBadge>
              <StatusBadge tone="warning">Pending</StatusBadge>
              <StatusBadge tone="danger">Failed</StatusBadge>
              <StatusBadge tone="info">Synced</StatusBadge>
            </CardContent>
          </Card>
        </div>
      </section>

      {/* Table */}
      <section className="space-y-4">
        <h2 className="text-lead text-foreground">Table</h2>
        <Card>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-28">Invoice</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Method</TableHead>
                <TableHead className="text-right">Amount</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow>
                <TableCell className="font-mono font-medium tabular-nums">
                  INV001
                </TableCell>
                <TableCell>
                  <StatusBadge tone="success">Paid</StatusBadge>
                </TableCell>
                <TableCell>Credit Card</TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  $250.00
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-mono font-medium tabular-nums">
                  INV002
                </TableCell>
                <TableCell>
                  <StatusBadge tone="warning">Pending</StatusBadge>
                </TableCell>
                <TableCell>PayPal</TableCell>
                <TableCell className="text-right font-mono tabular-nums">
                  $150.00
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </Card>
      </section>
    </div>
  );
}
