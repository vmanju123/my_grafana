import { backendSrv } from 'app/core/services/backend_srv';
import { useEffect, useRef, useState } from 'react';
// import { useDebounce } from 'react-use';

/**
 * A custom hook that ensures the provided function is only called once
 * @param fn - The function to call once
 * @param deps - Dependency array to re-trigger the effect if needed (optional)
 * @returns The result of the function call
 */

interface FetchResult<T> {
  folders: T | undefined;
  error: Error | null;
}

function useProvisionDashboards<T>(fn: () => Promise<T>, deps: any[] = []): FetchResult<T> {
  const [folders, setFolders] = useState<T | undefined>(undefined);
  const [error, setError] = useState<Error | null>(null);
  const called = useRef(false);

  useEffect(() => {
    if (called.current) return;

    called.current = true;

    const fetchData = async () => {
      try {
        backendSrv.getDashboards().then((folders: any) => {
          setFolders(folders);
        });
      } catch (error) {
        setError(error as Error);
      }
    };

    fetchData();
  }, []);

  return { folders, error };
}

export default useProvisionDashboards;
