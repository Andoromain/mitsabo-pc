<template>
  <v-dialog :model-value="!!store.confirm" max-width="520" persistent>
    <v-card v-if="store.confirm" class="pa-2">
      <v-card-item>
        <template #prepend>
          <v-avatar :color="store.confirm.color" variant="tonal" rounded="lg">
            <v-icon :icon="store.confirm.icon" />
          </v-avatar>
        </template>
        <v-card-title>{{ store.confirm.title }}</v-card-title>
      </v-card-item>
      <v-card-text>
        <p class="text-body-1 text-pre-wrap">{{ store.confirm.text }}</p>
        <v-table v-if="store.confirm.details" density="compact" class="mt-4 rounded-lg bg-surface-variant">
          <tbody>
            <tr v-for="(v, k) in store.confirm.details" :key="k">
              <td class="text-medium-emphasis">{{ k }}</td>
              <td class="font-weight-medium">{{ Array.isArray(v) ? v.join(', ') : v }}</td>
            </tr>
          </tbody>
        </v-table>
      </v-card-text>
      <v-card-actions class="px-4 pb-3">
        <v-spacer />
        <v-btn variant="text" @click="close(false)">Annuler</v-btn>
        <v-btn :color="store.confirm.color" variant="flat" @click="close(true)">{{ store.confirm.okText }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup>
import { store } from '../store'

function close(ok) {
  const c = store.confirm
  store.confirm = null
  c.resolve(ok)
}
</script>
