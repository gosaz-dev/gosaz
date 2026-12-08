import type React from "react";
import {
  ChevronDown,
  Download,
  FileCode,
  FileSpreadsheet,
  Loader2,
  Plus,
} from "lucide-react";
import type { Metadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../../components/ui/dropdown-menu";
import { PageHeader } from "../../components/ui/page-header";

export interface ListHeaderProps {
  metadata: Metadata;
  totalCount: number;
  exporting: boolean;
  onExport: (format: "csv" | "json") => void;
  onCreate: () => void;
  ListTitle: React.ElementType;
  ActionHeader: React.ElementType;
}

/**
 * Page header for the workbench list view: display title, record count,
 * export menu, and primary "New <model>" button.
 */
export function ListHeader({
  metadata,
  totalCount,
  exporting,
  onExport,
  onCreate,
  ListTitle,
  ActionHeader,
}: ListHeaderProps) {
  return (
    <ListTitle>
      <PageHeader
        className="border-b-0 pb-0 [&>div:first-child]:flex-col sm:[&>div:first-child]:flex-row [&>div:first-child]:items-stretch sm:[&>div:first-child]:items-start [&>div:first-child]:gap-3 [&>div:first-child>div:last-child]:w-full sm:[&>div:first-child>div:last-child]:w-auto"
        eyebrow="Records"
        title={<span className="font-display">{metadata.verbose_name_plural}</span>}
        description={metadata.description || undefined}
        meta={
          <span>
            <span className="font-mono tabular-nums font-semibold">
              {totalCount.toLocaleString()}
            </span>{" "}
            {totalCount === 1 ? "record" : "records"}
          </span>
        }
        actions={
          <ActionHeader className="flex flex-wrap items-center gap-2 w-full sm:w-auto">
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  data-testid="export-select"
                  variant="outline"
                  size="sm"
                  className="h-9 gap-1.5 flex-1 sm:flex-none justify-center"
                  disabled={exporting}
                >
                  {exporting ? (
                    <Loader2 className="h-3.5 w-3.5 animate-spin" />
                  ) : (
                    <Download className="h-3.5 w-3.5 text-muted-foreground" />
                  )}
                  <span>Export</span>
                  <ChevronDown className="h-3 w-3 text-muted-foreground" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-44">
                <DropdownMenuItem
                  data-testid="export-csv"
                  className="gap-2 cursor-pointer text-meta"
                  onClick={() => onExport("csv")}
                >
                  <FileSpreadsheet className="h-4 w-4 text-success" />
                  <span>Export CSV</span>
                </DropdownMenuItem>
                <DropdownMenuItem
                  data-testid="export-json"
                  className="gap-2 cursor-pointer text-meta"
                  onClick={() => onExport("json")}
                >
                  <FileCode className="h-4 w-4 text-info" />
                  <span>Export JSON</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
            {metadata.permissions.add && (
              <Button
                data-testid="create-button"
                size="sm"
                className="h-9 gap-1.5 flex-1 sm:flex-none justify-center max-w-full"
                onClick={onCreate}
              >
                <Plus className="h-3.5 w-3.5 shrink-0" />
                <span className="truncate">New {metadata.verbose_name}</span>
              </Button>
            )}
          </ActionHeader>
        }
      />
    </ListTitle>
  );
}
