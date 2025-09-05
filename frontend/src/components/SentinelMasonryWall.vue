<script setup>
import MasonryWall from '@/components/MasonryWall.vue';
import ImageSlot from '@/components/ImageSlot.vue';
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue';

// ...existing code...

// accept fetcher and limit from parent
const props = defineProps({
  // fetchPins(count, offset) => Promise<array | { data: array } | { items: array }>
  fetchPins: {
    type: Function,
    required: true,
  },
  limit: {
    type: Number,
    default: 10,
  },
});

const pins = ref([]);
const loading = ref(false);
const hasMore = ref(true);
const offset = ref(0);
// keep lowestColumn as a ref so child can update it via event
const lowestColumn = ref(0);

async function loadPins(count = props.limit) {
  if (loading.value || !hasMore.value) return;
  loading.value = true;
  try {
    const result = await props.fetchPins(count, offset.value);
    // normalize possible shapes
    console.log(result);
    const newPins = Array.isArray(result)
      ? result
      : result && Array.isArray(result.data)
        ? result.data
        : result && Array.isArray(result.data.images)
          ? result.data.images
          : [];

    if (newPins.length === 0) {
      hasMore.value = false;
    } else {
      pins.value = pins.value.concat(newPins);
      offset.value += newPins.length;
    }
  } catch (error) {
    console.error('Failed to fetch images:', error);
  } finally {
    loading.value = false;
  }
}

function fillWall() {
  if (!loading.value && hasMore.value) {
    loadPins();
  }
}

function isWallNotFull() {
  return (
    window.scrollY + window.innerHeight > (lowestColumn.value || 0) &&
    hasMore.value &&
    !loading.value
  );
}

onMounted(async () => {
  // initial fill, limited iterations to avoid infinite loop
  for (let i = 0; i < 10 && isWallNotFull(); i++) {
    await loadPins();
    await nextTick();
  }

  window.addEventListener('scroll', fillWall);
});

onBeforeUnmount(() => {
  window.removeEventListener('scroll', fillWall);
});
</script>

<template>
  <div>
    <MasonryWall
      :pins="pins"
      class="mt-5"
      @update:min_column_height="lowestColumn = $event"
    >
      <template #default="{ item, showText }">
        <ImageSlot :item="item" :showText="showText" />
      </template>
    </MasonryWall>
  </div>
  <div
    id="scroll-sentinel"
    class="h-8 flex items-center justify-center text-gray-400"
  >
    <span v-if="loading">Loading more...</span>
    <span v-else-if="!hasMore">No more images</span>
    <span v-else>sentinel prime</span>
  </div>
</template>
