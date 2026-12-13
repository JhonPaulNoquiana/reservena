import { useQuery } from '@tanstack/react-query';
import { RefreshCw } from 'lucide-react';
import { z } from 'zod';
import { Button } from '@/components/ui/button';
import { ApiError, createApiClient } from '@/lib/api-client';

const healthSchema = z.object({
  data: z.object({
    status: z.literal('ok'),
    service: z.literal('reservena-api'),
  }),
  request_id: z.string().min(8),
});

export default function DevelopmentStatus({
  apiBaseUrl,
}: {
  apiBaseUrl: string;
}) {
  const query = useQuery({
    queryKey: ['health', apiBaseUrl],
    queryFn: ({ signal }) =>
      createApiClient(apiBaseUrl).request('/health', healthSchema, { signal }),
  });
  let message = 'Checking backend…';
  if (query.isError) {
    message =
      query.error instanceof ApiError && query.error.kind === 'timeout'
        ? 'Backend request timed out'
        : query.error instanceof ApiError &&
            query.error.kind === 'invalid_response'
          ? 'Invalid backend response'
          : 'Backend unavailable';
  } else if (query.isSuccess && !query.isFetching)
    message = 'Backend connected';
  return (
    <aside className="development-status" aria-label="Development environment">
      <strong>Development</strong>
      <p role="status" aria-live="polite" className="connection-message">
        <span
          aria-hidden="true"
          className={`status-dot ${query.isFetching ? 'pending' : query.isError ? 'error' : 'success'}`}
        />
        {query.isFetching ? 'Checking backend…' : message}
      </p>
      <Button
        variant="outline"
        size="sm"
        onClick={() => {
          void query.refetch();
        }}
        disabled={query.isFetching}
      >
        <RefreshCw data-icon="inline-start" aria-hidden="true" />
        Check again
      </Button>
    </aside>
  );
}
