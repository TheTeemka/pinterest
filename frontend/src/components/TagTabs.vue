<script setup>
import { computed } from 'vue';

const props = defineProps({
  tabs: {
    type: Array,
    required: true,
  },
  tabValue: {
    type: Number,
    default: 0,
  },
});

const emit = defineEmits(['update:tabValue']);
const activeTab = computed({
  get: () => props.tabValue,
  set: (val) => emit('update:tabValue', val),
});

function selectTab(idx) {
  activeTab.value = idx;
  console.log(activeTab.value, idx);
}
</script>

<template>
  <div class="flex space-x-2">
    <button
      v-for="(tab, idx) in tabs"
      :key="tab"
      @click="selectTab(idx)"
      class="text-md font-medium px-2 pb-2 transition-colors duration-100 focus:outline-none"
      :class="
        activeTab === idx ? 'text-black' : 'text-gray-400 hover:text-black'
      "
    >
      {{ tab }}
      <span
        v-if="activeTab === idx"
        class="block h-0.5 bg-gray-600 rounded transition-all duration-100"
        style="bottom: -4px"
      ></span>
    </button>
  </div>
</template>
