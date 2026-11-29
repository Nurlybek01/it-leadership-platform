import { useEffect, useState } from 'react'
import { api } from '../api/client'

type State<T> = { path: string; data?: T; error?: string }

// GET-запрос с состоянием загрузки; при смене path данные сбрасываются.
export function useApiData<T>(path: string, reloadKey = 0) {
  const [state, setState] = useState<State<T>>({ path: '' })
  const key = `${path}#${reloadKey}`

  useEffect(() => {
    if (!path) return
    let active = true
    api<T>(path)
      .then((data) => { if (active) setState({ path: key, data }) })
      .catch((error: unknown) => {
        if (active) setState({ path: key, error: error instanceof Error ? error.message : 'Не удалось загрузить данные.' })
      })
    return () => { active = false }
  }, [path, key])

  const settled = state.path === key
  return { data: settled ? state.data : undefined, error: settled ? state.error : undefined, loading: !settled }
}
