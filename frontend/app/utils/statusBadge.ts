export function getStatusBadgeClass(status: string): string {
  if (!status) {
    return 'bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-500/30'
  }
  const st = status.toLowerCase()
  if (st.includes('lead')) {
    return 'bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-500/30'
  }
  if (st.includes('hot')) {
    return 'bg-rose-100 dark:bg-rose-500/20 text-rose-800 dark:text-rose-300 border-rose-200 dark:border-rose-500/30'
  }
  if (st.includes('prospect') || st.includes('prospek')) {
    return 'bg-blue-100 dark:bg-sky-500/20 text-blue-800 dark:text-sky-300 border-blue-200 dark:border-sky-500/30'
  }
  if (st.includes('sbg') || st.includes('deal') || st.includes('do')) {
    return 'bg-emerald-100 dark:bg-emerald-500/20 text-emerald-800 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30'
  }
  if (st.includes('pelunasan')) {
    return 'bg-indigo-100 dark:bg-indigo-500/20 text-indigo-800 dark:text-indigo-300 border-indigo-200 dark:border-indigo-500/30'
  }
  if (st.includes('batal')) {
    return 'bg-slate-200 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-300 dark:border-slate-700'
  }
  return 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700'
}
