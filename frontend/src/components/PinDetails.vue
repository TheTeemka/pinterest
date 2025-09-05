<script setup>
import { defineProps } from 'vue';

defineProps({
  pin: {
    type: Object,
    required: true,
  },
});
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold mb-2">{{ pin.title }}</h1>
    <p class="text-gray-700">{{ pin.description }}</p>
  </div>
</template>
