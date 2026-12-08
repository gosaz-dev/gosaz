import { Outlet, createRootRoute } from '@tanstack/react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Suspense } from 'react';
import { Loader2 } from 'lucide-react';
import { Toaster } from '../components/ui/toaster';
import { queryClientDefaultOptions } from '../api/queryPolicy';

const queryClient = new QueryClient({
  defaultOptions: queryClientDefaultOptions,
});

export const Route = createRootRoute({
  component: () => (
    <QueryClientProvider client={queryClient}>
      <div className="min-h-screen bg-background">
        <Suspense
          fallback={
            <div
              className="flex min-h-[50vh] w-full items-center justify-center"
              role="status"
              aria-label="Loading"
            >
              <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" aria-hidden />
            </div>
          }
        >
          <Outlet />
        </Suspense>
        <Toaster />
      </div>
    </QueryClientProvider>
  ),
});
