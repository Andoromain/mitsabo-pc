<template>
  <v-card-item>
    <template #prepend>
      <v-avatar :color="color" variant="tonal" rounded="lg" size="36">
        <v-icon :icon="icon" size="20" />
      </v-avatar>
    </template>
    <v-card-title class="text-subtitle-1 font-weight-bold">{{ title }}</v-card-title>
    <v-card-subtitle v-if="subtitle">{{ subtitle }}</v-card-subtitle>
    <template #append>
      <slot />
    </template>
  </v-card-item>
</template>

<script setup>
defineProps({ title: String, subtitle: String, icon: String, color: { type: String, default: 'primary' } })
</script>
