import { Link, useParams } from '@tanstack/react-router';
import { Loader2 } from 'lucide-react';
import { useModelMetadata } from '../api/hooks/adminHooks';
import { getApiErrorStatus, isRetryableError, parseApiError } from '../api/errors';
import ModelListPage from '../pages/ModelListPage';
import ModelUpsertPage from '../pages/ModelUpsertPage';
import ModelViewPage from '../pages/ModelViewPage';
import AdminLayout from './layout/AdminLayout';
import { Button } from './ui/button';
import { ErrorState } from './ui/error-state';

interface DynamicModelPageProps {
  mode: 'list' | 'create' | 'edit' | 'detail';
}

export default function DynamicModelPage({ mode }: DynamicModelPageProps) {
  const { model, id } = useParams({ strict: false }) as {
    model?: string;
    id?: string;
  };
  const { data: metadata, isLoading, error, refetch } = useModelMetadata(model as string);

  if (isLoading) {
    return (
      <AdminLayout>
        <div
          className="flex h-96 items-center justify-center"
          role="status"
          aria-label="Loading model"
        >
          <Loader2 className="h-8 w-8 animate-spin text-primary" aria-hidden />
        </div>
      </AdminLayout>
    );
  }

  if (error || !metadata) {
    const status = getApiErrorStatus(error);
    const backToDashboard = (
      <Button asChild variant="outline">
        <Link to="/">Back to dashboard</Link>
      </Button>
    );

    if (status === 404 || (!error && !metadata)) {
      return (
        <AdminLayout>
          <ErrorState
            status={404}
            title="Model not found"
            description={`No model named "${model ?? ''}" is registered.`}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    if (status === 403) {
      return (
        <AdminLayout>
          <ErrorState
            status={403}
            title="Permission denied"
            description={`You don't have permission to view ${model ?? 'this model'}.`}
            action={backToDashboard}
          />
        </AdminLayout>
      );
    }

    const parsed = parseApiError(
      error,
      `Failed to load metadata for "${model ?? ''}".`
    );
    return (
      <AdminLayout>
        <ErrorState
          status={status}
          title="Could not load model"
          description={parsed.message}
          action={
            <div className="flex flex-wrap items-center justify-center gap-2">
              {isRetryableError(error) && (
                <Button variant="outline" onClick={() => refetch?.()}>
                  Retry
                </Button>
              )}
              {backToDashboard}
            </div>
          }
        />
      </AdminLayout>
    );
  }

  // Layout logic based on metadata (could be used for more complex switching)

  if (mode === 'list') {
    return <ModelListPage key={model} />;
  }

  if (mode === 'create' || mode === 'edit') {
    return (
      <ModelUpsertPage
        key={mode === 'edit' ? `${model}-${id ?? ''}` : model}
        mode={mode as any}
      />
    );
  }

  return <ModelViewPage key={`${model}-${id ?? ''}`} />;
}
