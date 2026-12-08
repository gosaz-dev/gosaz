import type { Metadata } from "../../api/types";

export interface RecordPermissions {
  isExisting: boolean;
  canAdd: boolean;
  canChange: boolean;
  canDelete: boolean;
  canEdit: boolean;
  /** True when the user lacks change permission on an existing record. */
  isReadOnlyUser: boolean;
  /** True when fields should render as a read-only description list. */
  isDetailView: boolean;
  /** True when editing/submitting is disallowed (detail view or no change permission). */
  readOnly: boolean;
}

/**
 * Derives record mode and edit/view permissions from model metadata.
 */
export function useRecordPermissions(
  metadata: Metadata | undefined,
  mode: "create" | "edit" | "detail"
): RecordPermissions {
  const isExisting = mode === "edit" || mode === "detail";
  const canAdd = metadata?.permissions
    ? Boolean(metadata.permissions.add)
    : true;
  const canChange = metadata?.permissions
    ? Boolean(metadata.permissions.change)
    : true;
  const canDelete = metadata?.permissions
    ? Boolean(metadata.permissions.delete)
    : false;
  const canEdit = mode === "detail" && canChange;
  const isReadOnlyUser = isExisting && !canChange;
  const isDetailView = mode === "detail" || isReadOnlyUser;
  const readOnly = isDetailView || (mode === "create" && !canAdd);

  return {
    isExisting,
    canAdd,
    canChange,
    canDelete,
    canEdit,
    isReadOnlyUser,
    isDetailView,
    readOnly,
  };
}
