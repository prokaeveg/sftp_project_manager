import { onScopeDispose, watch } from 'vue'

export function useAutoDismiss(message: () => string, dismiss: () => void, duration: number) {
 let timer: ReturnType<typeof setTimeout> | undefined
 let remaining = duration
 let deadline = 0
 const paused = new Set<string>()
 function cancel() {
  if (timer !== undefined) clearTimeout(timer)
  timer = undefined
 }
 function schedule() {
  if (!message() || paused.size) return
  deadline = Date.now() + remaining
  timer = setTimeout(() => { timer = undefined; dismiss() }, remaining)
 }
 watch(message, value => {
  cancel()
  remaining = duration
  if (!value) paused.clear()
  schedule()
 }, { immediate: true, flush: 'sync' })
 onScopeDispose(cancel)
 return {
  pause(reason: string) {
   if (timer !== undefined) remaining = Math.max(0, deadline - Date.now())
   cancel()
   paused.add(reason)
  },
  resume(reason: string) {
   if (!paused.delete(reason)) return
   if (!paused.size) schedule()
  },
 }
}
