<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import type { Project } from '../bridge'

const props = defineProps<{ projects: Project[]; activeID: string; openIDs: string[]; disabled: boolean; refresh: () => Promise<void> }>()
const emit = defineEmits<{ select: [id: string, trigger: HTMLButtonElement]; create: [] }>()
const trigger = ref<HTMLButtonElement>()
const menu = ref<HTMLDivElement>()
const expanded = ref(false)
const loading = ref(false)
const position = ref({ top: '48px', left: '12px' })
const active = computed(() => props.projects.find(p => p.id === props.activeID))
const opened = computed(() => new Set([...props.openIDs, props.activeID]))
const groups = computed(() => [
 { title: 'Открытые проекты', testID: 'open-projects', projects: props.projects.filter(p => opened.value.has(p.id)) },
 { title: 'Другие проекты', testID: 'closed-projects', projects: props.projects.filter(p => !opened.value.has(p.id)) },
])
function initials(name: string) { return name.trim().split(/[\s_-]+/).map(s => s[0]).join('').slice(0, 2).toUpperCase() }
function close() { menu.value?.hidePopover() }
async function toggle() {
 if (props.disabled || loading.value) return
 if (expanded.value) { close(); return }
 loading.value = true
 try { await props.refresh(); await nextTick() } finally { loading.value = false }
 if (props.disabled || !trigger.value?.isConnected) return
 const rect = trigger.value!.getBoundingClientRect()
 position.value = { top: `${rect.bottom + 7}px`, left: `${Math.max(8, Math.min(rect.left, innerWidth - 360))}px` }
 menu.value?.showPopover()
 await nextTick()
 Array.from(menu.value!.querySelectorAll<HTMLButtonElement>('[data-project-id]')).find(button => button.dataset.projectId === props.activeID)?.focus()
 if (!menu.value?.contains(document.activeElement)) menu.value?.querySelector<HTMLButtonElement>('button')?.focus()
}
function select(id: string) {
 close()
 if (trigger.value) emit('select', id, trigger.value)
}
function create() { close(); emit('create') }
function onKeydown(event: KeyboardEvent) {
 const buttons = Array.from(menu.value!.querySelectorAll<HTMLButtonElement>('button:not(:disabled)'))
 const index = buttons.indexOf(document.activeElement as HTMLButtonElement)
 let next = -1
 if (event.key === 'ArrowDown') next = (index + 1) % buttons.length
 if (event.key === 'ArrowUp') next = (index - 1 + buttons.length) % buttons.length
 if (event.key === 'Home') next = 0
 if (event.key === 'End') next = buttons.length - 1
 if (event.key === 'Escape') { event.preventDefault(); close(); trigger.value?.focus() }
 if (next >= 0) { event.preventDefault(); buttons[next]?.focus() }
}
</script>

<template>
 <button ref="trigger" type="button" class="project-switcher-trigger" data-testid="project-select" :value="activeID" :disabled="disabled || loading" aria-haspopup="menu" :aria-expanded="expanded" aria-controls="project-switcher-menu" @click="toggle" @keydown.down.prevent="!expanded && toggle()">
  <span v-if="active" class="project-badge" :style="{ '--badge-color': active.color || '#517bbd' }">{{ initials(active.name) }}</span>
  <span class="project-trigger-name">{{ active?.name || 'Выбрать проект' }}</span><svg class="project-chevron" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="m4 6 4 4 4-4" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
 </button>
 <div id="project-switcher-menu" ref="menu" popover="auto" role="menu" aria-label="Проекты" class="project-switcher-menu" data-testid="project-menu" :style="position" @toggle="expanded = ($event as ToggleEvent).newState === 'open'" @keydown="onKeydown">
  <button type="button" role="menuitem" data-testid="create-project" class="new-project-item" @click="create"><span aria-hidden="true">＋</span> Новый проект</button>
  <div class="project-menu-separator" role="separator"></div>
  <template v-for="group in groups" :key="group.testID">
   <section v-if="group.projects.length" role="group" :aria-label="group.title" :data-testid="group.testID">
    <h3>{{ group.title }}</h3>
    <button v-for="item in group.projects" :key="item.id" type="button" role="menuitem" class="project-menu-item" :class="{ current: item.id === activeID }" :data-project-id="item.id" :title="item.localRoot" @click="select(item.id)">
     <span class="project-badge" :style="{ '--badge-color': item.color || '#517bbd' }">{{ initials(item.name) }}</span>
     <span class="project-item-text"><span class="project-item-name">{{ item.name }}</span><span class="project-item-path">{{ item.localRoot }}</span></span>
     <span v-if="item.id === activeID" class="project-current" aria-label="Текущий проект">✓</span>
    </button>
   </section>
  </template>
  <p v-if="!projects.length" class="projects-empty">Сохранённых проектов пока нет</p>
 </div>
</template>

<style scoped>
.project-switcher-trigger{display:flex;align-items:center;gap:8px;min-width:0;max-width:300px;padding:5px 8px;background:#23272d80;border:0;border-radius:5px;color:#eef1f6;font-size:13px;text-align:left}
.project-switcher-trigger:hover,.project-switcher-trigger[aria-expanded=true]{background:#343b43}
.project-trigger-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.project-chevron{display:block;flex:0 0 14px;align-self:center;width:14px;height:14px;margin-left:4px;color:#9aa8b8}
.project-badge{display:grid;place-items:center;width:23px;height:23px;flex:0 0 23px;border-radius:5px;background:color-mix(in srgb,var(--badge-color,#517bbd) 30%,#343943);color:#f4f6fa;font-size:10px;font-weight:600}
.project-switcher-menu{position:fixed;inset:auto;margin:0;width:min(350px,calc(100vw - 16px));max-height:min(560px,calc(100vh - 72px));overflow:auto;box-sizing:border-box;padding:6px;background:#25282d;border:1px solid #454b54;border-radius:8px;color:var(--text);box-shadow:0 12px 36px #0008}
.project-switcher-menu button{display:flex;align-items:center;width:100%;gap:9px;padding:9px 10px;border:0;border-radius:4px;background:transparent;text-align:left;color:inherit;cursor:pointer}
.project-switcher-menu button:hover,.project-switcher-menu button:focus-visible{background:#334f76;outline:0}
.project-menu-separator{height:1px;background:#3b4048;margin:6px 4px}.project-switcher-menu section+section{border-top:1px solid #3b4048;margin-top:6px;padding-top:4px}
.project-switcher-menu h3{margin:8px 10px 4px;font-size:11px;line-height:1.4;font-weight:400;color:#8f98a6}
.project-menu-item.current{background:#2d3540}.project-item-text{display:flex;flex-direction:column;gap:3px;min-width:0;flex:1}.project-item-name,.project-item-path{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.project-item-name{font-size:13px;color:#eef1f6}.project-item-path{font-size:11px;color:#8f98a6}.project-current{color:#a7c5ed;font-size:12px}.projects-empty{margin:12px 10px;color:var(--muted);font-size:12px}
</style>
