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
  <div class="border-t pt-4">
    <h3 class="font-semibold mb-2">Comments</h3>
    <div class="space-y-2 mb-4">
      <div v-for="comment in pin.comments || []" :key="comment.id" class="flex">
        <img
          :src="comment.userAvatar || 'https://via.placeholder.com/30'"
          :alt="comment.user"
          class="w-8 h-8 rounded-full mr-2"
        />
        <div>
          <p class="font-semibold text-sm">{{ comment.user }}</p>
          <p class="text-sm">{{ comment.text }}</p>
        </div>
      </div>
    </div>
    <input
      type="text"
      placeholder="Add a comment..."
      class="w-full p-2 border rounded"
    />
  </div>
</template>
