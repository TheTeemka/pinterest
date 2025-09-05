<script setup>
import { defineProps } from 'vue';
// import Placeholder from '@/assets/placeholder-thin.svg';
defineProps({
  user: {
    type: Object,
    required: true,
  },
});
</script>

<template>
  <div class="flex items-center">
    <!-- <img
      :src="user?.avatar || ''"
      :alt="user?.name"
      class="w-10 h-10 rounded-full mr-3"
    /> -->
    <div>
      <p class="font-semibold">{{ user?.name ? `By ${user.name}` : '' }}</p>
    </div>
  </div>
</template>
