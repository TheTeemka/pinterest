<script setup>
import { defineProps, ref } from 'vue';
defineProps({
  item: {
    type: Object,
    required: true,
  },
  showText: {
    type: Boolean,
    default: true,
  },
});

const isHovered = ref(false);
</script>

<template>
  <div
    :style="{
      background: item.bg_hex_color || '#ccc',
    }"
    class="relative"
    @mouseover="isHovered = true"
    @mouseout="isHovered = false"
  >
    <img
      :src="item.url"
      :width="item.width"
      :height="item.height"
      class="w-full h-full object-contain rounded-xl"
    />
    <div v-if="showText && item.title" class="p-2">
      <h2 class="text-gray-800 font-medium text-sm">
        {{
          item.title && item.title.length > 20
            ? item.title.slice(0, 17) + '...'
            : item.title
        }}
      </h2>
    </div>
    <RouterLink
      :to="`/pin/${item.id}`"
      v-show="isHovered"
      class="absolute top-0 left-0 bg-black opacity-40 w-full h-full transition-opacity duration-300"
    ></RouterLink>
  </div>
</template>
