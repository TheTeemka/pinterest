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
    <img :src="pin.url" :width="pin.width" :height="pin.height" />
  </div>
</template>
