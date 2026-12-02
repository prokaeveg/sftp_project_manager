import test from 'node:test'
import assert from 'node:assert/strict'
import { effectScope, ref } from 'vue'
import { useAutoDismiss } from '../src/auto-dismiss.ts'

function fixture(t, duration) {
 t.mock.timers.enable({ apis: ['setTimeout', 'Date'] })
 const message = ref('Message'), scope = effectScope()
 let dismissed = 0
 const timer = scope.run(() => useAutoDismiss(() => message.value, () => { dismissed++; message.value = '' }, duration))
 t.after(() => scope.stop())
 return { timer, message, scope, count: () => dismissed }
}

test('notifications expire at the configured duration', t => {
 const f = fixture(t, 5000)
 t.mock.timers.tick(4999); assert.equal(f.count(), 0)
 t.mock.timers.tick(1); assert.equal(f.count(), 1)
})

test('new messages restart the countdown and clearing cancels it', t => {
 const f = fixture(t, 8000)
 t.mock.timers.tick(7000); f.message.value = 'Another error'
 t.mock.timers.tick(7000); assert.equal(f.count(), 0)
 f.message.value = ''; t.mock.timers.tick(8000); assert.equal(f.count(), 0)
})

test('hover and focus pause independently and resume the remaining time', t => {
 const f = fixture(t, 8000)
 t.mock.timers.tick(3000); f.timer.pause('hover'); f.timer.pause('focus')
 t.mock.timers.tick(20000); f.timer.resume('hover')
 t.mock.timers.tick(20000); assert.equal(f.count(), 0)
 f.timer.resume('focus'); t.mock.timers.tick(4999); assert.equal(f.count(), 0)
 t.mock.timers.tick(1); assert.equal(f.count(), 1)
})

test('unmounting cancels a pending dismissal', t => {
 const f = fixture(t, 5000)
 f.scope.stop(); t.mock.timers.tick(10000); assert.equal(f.count(), 0)
})
