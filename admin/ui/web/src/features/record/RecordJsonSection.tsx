import { useEffect, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, ChevronRight, Copy } from "lucide-react";
import { Button } from "../../components/ui/button";
import { useToast } from "../../hooks/use-toast";
import { cn } from "../../lib/utils";

interface RecordJsonSectionProps {
  objectData: Record<string, any>;
}

/**
 * Displays the pretty-printed record JSON payload with clipboard copy support.
 */
export function RecordJsonSection({ objectData }: RecordJsonSectionProps) {
  const { toast } = useToast();
  const [copiedJSON, setCopiedJSON] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const resetTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const payload = useMemo(
    () => JSON.stringify(objectData, null, 2),
    [objectData]
  );

  useEffect(() => {
    return () => {
      if (resetTimerRef.current) {
        clearTimeout(resetTimerRef.current);
      }
    };
  }, []);

  const copyJSON = async () => {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(payload);
      } else {
        // Fallback for insecure contexts / older browsers.
        const area = document.createElement("textarea");
        area.value = payload;
        area.style.position = "fixed";
        area.style.opacity = "0";
        document.body.appendChild(area);
        area.select();
        document.execCommand("copy");
        area.remove();
      }
      setCopiedJSON(true);
      toast({
        title: "Copied to clipboard",
        description: "Full record JSON copied.",
      });
      if (resetTimerRef.current) {
        clearTimeout(resetTimerRef.current);
      }
      resetTimerRef.current = setTimeout(() => setCopiedJSON(false), 2000);
    } catch {
      toast({
        title: "Copy failed",
        description: "Could not access the clipboard in this browser.",
        variant: "destructive",
      });
    }
  };

  return (
    <section
      id="section-json"
      aria-labelledby="section-json-heading"
      data-record-section
      data-testid="record-json-section"
      className="rounded-lg border border-border bg-surface-2 scroll-mt-20"
    >
      <header
        className={cn(
          "flex flex-wrap items-center justify-between gap-3 px-5 py-3.5",
          !collapsed && "border-b border-border-subtle"
        )}
      >
        <div className="flex flex-wrap items-center gap-2.5">
          <h2 id="section-json-heading" className="m-0">
            <button
              type="button"
              aria-expanded={!collapsed}
              aria-controls="section-json-body"
              onClick={() => setCollapsed((v) => !v)}
              className="inline-flex items-center gap-2 rounded-sm text-left font-display text-lead font-semibold text-foreground hover:text-primary transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              {collapsed ? (
                <ChevronRight
                  className="h-4 w-4 shrink-0 text-muted-foreground"
                  aria-hidden
                />
              ) : (
                <ChevronDown
                  className="h-4 w-4 shrink-0 text-muted-foreground"
                  aria-hidden
                />
              )}
              <span>JSON</span>
            </button>
          </h2>
          <p className="text-meta text-muted-foreground">Raw record payload</p>
        </div>

        <Button
          type="button"
          variant="outline"
          size="sm"
          data-testid="copy-json"
          onClick={copyJSON}
          className="gap-1.5 text-meta"
        >
          {copiedJSON ? (
            <>
              <Check className="h-3.5 w-3.5 text-success" />
              Copied
            </>
          ) : (
            <>
              <Copy className="h-3.5 w-3.5" />
              Copy JSON
            </>
          )}
        </Button>
      </header>

      {!collapsed && (
        <div id="section-json-body" className="p-5">
          <pre
            data-testid="record-json-payload"
            className="max-h-[600px] overflow-x-auto rounded border border-border-subtle bg-surface-sunken p-4 font-mono text-meta text-foreground/90"
          >
            {payload}
          </pre>
        </div>
      )}
    </section>
  );
}
