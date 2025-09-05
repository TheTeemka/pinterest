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
  <div class="flex justify-between items-center">
    <div class="flex space-x-2">
      <button class="p-2 rounded-full hover:bg-gray-200"></button>
      <button class="p-2 rounded-full hover:bg-gray-200"></button>
    </div>
    <button class="px-6 py-2 rounded-xl font-semibold border hover:bg-gray-100">
      Save
    </button>
  </div>
</template>
