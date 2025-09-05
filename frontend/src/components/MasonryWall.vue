<script setup>
import { ref, computed, watch, nextTick } from 'vue';

const props = defineProps({
  pins: {
    type: Array,
    required: true,
  },
  columnWidth: {
    type: Number,
    default: 230,
  },
  gap: {
    type: Number,
    default: 16,
  },
  showText: {
    type: Boolean,
    default: true,
  },
});
const columnRefs = ref([]);

const columnsCount = computed(() => {
  // Responsive: adjust columns based on window width
  const width = window.innerWidth || 1200;
  return Math.max(1, Math.floor(width / (props.columnWidth + props.gap)));
});

const columns = computed(() => {
  const cols = Array.from({ length: columnsCount.value }, () => []);
  const heights = Array.from({ length: columnsCount.value }, () => 0);

  for (const pin of props.pins) {
    const lowest = heights.indexOf(Math.min(...heights));
    cols[lowest].push(pin);
    heights[lowest] += (pin.height / pin.width) * props.columnWidth + props.gap;
  }

  return cols;
});

const emits = defineEmits(['update:min_column_height']);

watch(columns, async () => {
  await nextTick();
  const heights = columnRefs.value.map((el) => (el ? el.offsetHeight : 0));
  const minHeight = Math.min(...heights);
  // console.log('Column heights:', heights, 'Min height:', minHeight);
  emits('update:min_column_height', minHeight);
});
</script>

<template>
  <div
    class="w-full"
    :style="{
      display: 'flex',
      gap: `${gap}px`,
    }"
  >
    <div
      v-for="(col, colIdx) in columns"
      :key="colIdx"
      class="flex-1 flex flex-col h-min"
      :style="{ gap: `${gap}px` }"
      :ref="(el) => (columnRefs[colIdx] = el)"
    >
      <div
        v-for="(item, idx) in col"
        :key="item.id || idx"
        class="rounded-xl overflow-hidden bg-gray-200 shadow"
      >
        <slot :item="item" :showText="showText"></slot>
      </div>
    </div>
  </div>
</template>
