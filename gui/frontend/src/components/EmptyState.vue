<template>
  <div class="d-flex flex-column align-center justify-center text-center pa-8 text-medium-emphasis">
    <v-icon :icon="icon" size="48" class="mb-3" />
    <div class="text-subtitle-1 mb-1">{{ title }}</div>
    <div v-if="text" class="text-body-2 mb-4">{{ text }}</div>
    <slot />
  </div>
</template>

<script setup>
defineProps({ icon: { type: String, default: 'mdi-information-outline' }, title: String, text: String })
</script>
