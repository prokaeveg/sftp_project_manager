<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useAutoDismiss } from '../auto-dismiss'

const props = defineProps<{ message: string }>()
const emit = defineEmits<{ dismiss: [] }>()
const expiry = useAutoDismiss(() => props.message, () => emit('dismiss'), 8000)
const popup = ref<HTMLDivElement>()

async function show() {
 await nextTick()
 const element = popup.value
 if (!element?.isConnected) return
 // A popover shares the browser's top layer with dialogs. Keeping it inside
 // the active dialog also keeps the close button interactive during a modal.
 if (element.matches(':popover-open')) element.hidePopover()
 element.showPopover()
}
onMounted(show)
watch(() => props.message, show)
</script>

<template>
 <div ref="popup" popover="manual" class="error-toast" role="alert" aria-atomic="true" data-testid="error-toast" @mouseenter="expiry.pause('hover')" @mouseleave="expiry.resume('hover')" @focusin="expiry.pause('focus')" @focusout="expiry.resume('focus')">
  <span class="error-toast-message">{{ message }}</span>
  <button type="button" aria-label="Закрыть ошибку" data-testid="error-toast-close" @click="$emit('dismiss')">×</button>
 </div>
</template>

<style scoped>
.error-toast{position:fixed;inset:16px 16px auto auto;margin:0;width:min(480px,calc(100vw - 32px));box-sizing:border-box;padding:12px 14px;border:1px solid #805158;border-radius:6px;background:#422b2e;color:#ffc1c1;box-shadow:0 8px 25px #0008;gap:12px;align-items:flex-start}
.error-toast:popover-open{display:flex}
.error-toast-message{flex:1;min-width:0;max-height:min(50vh,320px);overflow:auto;overflow-wrap:anywhere;white-space:pre-wrap}
.error-toast button{flex:none;margin:0;padding:0 4px;border:0;background:transparent;color:inherit;font-size:20px;line-height:1;cursor:pointer}
</style>
