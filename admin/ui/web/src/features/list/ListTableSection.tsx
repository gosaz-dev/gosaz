import type React from "react";
import type { useNavigate } from "@tanstack/react-router";
import { Plus, Search } from "lucide-react";
import type { FieldMetadata, Metadata, RelationMetadata } from "../../api/types";
import { Button } from "../../components/ui/button";
import { Checkbox } from "../../components/ui/checkbox";
import { Table, TableBody, TableCell, TableRow } from "../../components/ui/table";
import { ListCell } from "../../components/list/ListCell";
import { ListPagination } from "../../components/list/ListPagination";
import { ListRowActions } from "../../components/list/ListRowActions";
import { ListTableHeader } from "../../components/list/ListTableHeader";
import { cn } from "../../lib/utils";

export interface ListTableSectionProps {
  modelName: string;
  metadata: Metadata;
  objects: Record<string, any>[];
  displayFields: string[];
  fieldsByName: Map<string, FieldMetadata>;
  relationByField: Map<string, RelationMetadata>;
  display?: Record<string, Record<string, string>>;
  selectedIds: (string | number)[];
  openId: string | null;
  focusedIndex: number;
  sortField: string | null;
  sortDir: "asc" | "desc" | null;
  page: number;
  totalPages: number;
  totalCount: number;
  effectivePageSize: number;
  pageSizeOptions: number[];
  hasActiveSearchOrFilters: boolean;
  ListItem: React.ElementType;
  navigate: ReturnType<typeof useNavigate>;
  registerRowRef: (id: string | number, el: HTMLTableRowElement | null) => void;
  onSelectAll: (checked: boolean) => void;
  onToggleSelect: (id: string | number) => void;
  onToggleSort: (fieldName: string) => void;
  onOpenInspector: (id: string | number, index: number) => void;
  onDelete: (id: string | number) => void;
  deletePending: boolean;
  onClearFilters: () => void;
  onCreate: () => void;
  onPageSizeChange: (size: string) => void;
  onPrev: () => void;
  onNext: () => void;
}

/**
 * Renders the workbench data table (sticky header, 40px/compact rows, row
 * focus/selection states, empty state) and pagination footer.
 */
export function ListTableSection({
  modelName,
  metadata,
  objects,
  displayFields,
  fieldsByName,
  relationByField,
  display,
  selectedIds,
  openId,
  focusedIndex,
  sortField,
  sortDir,
  page,
  totalPages,
  totalCount,
  effectivePageSize,
  pageSizeOptions,
  hasActiveSearchOrFilters,
  ListItem,
  navigate,
  registerRowRef,
  onSelectAll,
  onToggleSelect,
  onToggleSort,
  onOpenInspector,
  onDelete,
  deletePending,
  onClearFilters,
  onCreate,
  onPageSizeChange,
  onPrev,
  onNext,
}: ListTableSectionProps) {
  const from = totalCount === 0 ? 0 : (page - 1) * effectivePageSize + 1;
  const to = Math.min(page * effectivePageSize, totalCount);
  const selectedIdSet = new Set(selectedIds.map(String));
  const allSelected =
    objects.length > 0 && objects.every((o) => selectedIdSet.has(String(o.id)));
  const someSelected =
    !allSelected && objects.some((o) => selectedIdSet.has(String(o.id)));

  const linkFields = metadata.list_display_links ?? displayFields.slice(0, 1);
  const canChange = metadata.permissions.change;
  const recordRoute = canChange ? "/$model/$id" : "/$model/$id/view";

  const handleRowNavigate = (id: string | number) =>
    navigate({ to: recordRoute, params: { model: modelName, id: String(id) } });

  return (
    <div className="rounded-lg border border-border-subtle bg-surface-2 overflow-hidden">
      <div
        className="overflow-auto max-h-[70vh]"
        style={{ ["--sticky-id-offset" as string]: "3rem" }}
      >
        <Table noWrapper className="tabular-nums">
          <ListTableHeader
            allSelected={allSelected}
            someSelected={someSelected}
            onSelectAll={onSelectAll}
            displayFields={displayFields}
            fieldsByName={fieldsByName}
            sortableBy={metadata.sortable_by}
            sortField={sortField}
            sortDir={sortDir}
            onToggleSort={onToggleSort}
          />
          <TableBody>
            {objects.length === 0 ? (
              <TableRow>
                <TableCell
                  colSpan={displayFields.length + 2}
                  className="py-16 text-center text-muted-foreground"
                >
                  <div className="mx-auto flex max-w-sm flex-col items-center gap-2">
                    <Search className="h-9 w-9 opacity-20" />
                    {hasActiveSearchOrFilters ? (
                      <>
                        <p className="text-ui font-medium text-foreground">
                          No results found
                        </p>
                        <p className="text-meta">
                          Try adjusting your search or filters.
                        </p>
                        <Button
                          variant="outline"
                          size="sm"
                          data-testid="clear-filters"
                          className="mt-2"
                          onClick={onClearFilters}
                        >
                          Clear search & filters
                        </Button>
                      </>
                    ) : (
                      <>
                        <p className="text-ui font-medium text-foreground">
                          No {metadata.verbose_name_plural.toLowerCase()} yet
                        </p>
                        {metadata.permissions.add && (
                          <Button
                            variant="outline"
                            size="sm"
                            className="mt-2"
                            onClick={onCreate}
                          >
                            <Plus className="h-3.5 w-3.5 mr-1.5" />
                            New {metadata.verbose_name}
                          </Button>
                        )}
                      </>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ) : (
              objects.map((obj, idx) => {
                const isSelected = selectedIdSet.has(String(obj.id));
                const isOpen =
                  openId !== null && String(obj.id) === String(openId);
                const isFocused = focusedIndex === idx;
                const rowTabIndex =
                  isFocused || (focusedIndex < 0 && idx === 0) ? 0 : -1;
                return (
                  <ListItem
                    key={obj.id}
                    ref={(el: HTMLTableRowElement | null) =>
                      registerRowRef(obj.id, el)
                    }
                    tabIndex={rowTabIndex}
                    data-record-id={String(obj.id)}
                    onKeyDown={(e: React.KeyboardEvent<HTMLTableRowElement>) => {
                      if (e.target !== e.currentTarget) return;
                      if (e.key === "Enter") {
                        if (e.ctrlKey || e.metaKey) {
                          e.preventDefault();
                          handleRowNavigate(obj.id);
                        } else if (!e.altKey) {
                          e.preventDefault();
                          onOpenInspector(obj.id, idx);
                        }
                      }
                    }}
                    onClick={(e: React.MouseEvent<HTMLTableRowElement>) => {
                      if (e.ctrlKey || e.metaKey) {
                        e.preventDefault();
                        handleRowNavigate(obj.id);
                        return;
                      }
                      onOpenInspector(obj.id, idx);
                    }}
                    onAuxClick={(e: React.MouseEvent<HTMLTableRowElement>) => {
                      if (e.button === 1) {
                        e.preventDefault();
                        handleRowNavigate(obj.id);
                      }
                    }}
                    className={cn(
                      "group cursor-pointer border-b border-border-subtle transition-colors duration-fast ease-out hover:bg-surface-sunken/60 focus:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
                      isSelected && "bg-primary/[0.06] hover:bg-primary/10",
                      isOpen && "bg-surface-sunken",
                      isFocused && "ring-2 ring-inset ring-ring"
                    )}
                  >
                    <TableCell
                      onClick={(e) => e.stopPropagation()}
                      className={cn(
                        "w-[48px] pl-4 py-0 sticky left-0 z-20",
                        isOpen
                          ? "bg-surface-sunken"
                          : isSelected
                            ? "bg-primary-soft"
                            : "bg-surface-2"
                      )}
                    >
                      <Checkbox
                        data-testid={`select-${obj.id}`}
                        aria-label={`Select row ${obj.id}`}
                        checked={isSelected}
                        onChange={() => onToggleSelect(obj.id)}
                      />
                    </TableCell>
                    {displayFields.map((fieldName, colIdx) => (
                      <ListCell
                        key={fieldName}
                        fieldName={fieldName}
                        colIdx={colIdx}
                        obj={obj}
                        field={fieldsByName.get(fieldName)}
                        relation={relationByField.get(fieldName)}
                        navigate={navigate}
                        recordLinkModel={linkFields.includes(fieldName) ? modelName : undefined}
                        canChange={canChange}
                        isSelected={isSelected}
                        isOpen={isOpen}
                        display={display}
                      />
                    ))}
                    <ListRowActions
                      id={obj.id}
                      modelName={modelName}
                      permissions={metadata.permissions}
                      navigate={navigate}
                      onDelete={() => onDelete(obj.id)}
                      deletePending={deletePending}
                    />
                  </ListItem>
                );
              })
            )}
          </TableBody>
        </Table>
      </div>
      <ListPagination
        from={from}
        to={to}
        totalCount={totalCount}
        page={page}
        totalPages={totalPages}
        pageSize={effectivePageSize}
        pageSizeOptions={pageSizeOptions}
        onPageSizeChange={onPageSizeChange}
        onPrev={onPrev}
        onNext={onNext}
      />
    </div>
  );
}
