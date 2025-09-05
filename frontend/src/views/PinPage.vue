<script setup>
// import PinDetails from '@/components/PinDetails.vue';
import PinActions from '@/components/PinActions.vue';
import PinComments from '@/components/PinComments.vue';
import NavBar from '@/components/NavBar.vue';
import axios from 'axios';
import { onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import PinAuthor from '@/components/PinAuthor.vue';
import SentinelMasonryWall from '@/components/SentinelMasonryWall.vue';

const route = useRoute();

async function fetchPin(pinId) {
  const responsePin = await axios.get(`/api/images/${pinId}`);
  const dataPin = responsePin.data;
  if (!dataPin || dataPin.error) {
    throw new Error(dataPin?.error || 'Failed to load pin');
  }

  const responseUser = await axios.get(`/api/users/${dataPin.user_id}`);
  const dataUser = responseUser.data;
  if (!dataUser || dataUser.error) {
    throw new Error(dataUser?.error || 'Failed to load pin author');
  }

  return { ...dataPin, user: dataUser };
}

// fetchSimilarPins(count, offset) -> normalized array expected by SentinelMasonryWall
async function fetchSimilarPins(count = 10, offset = 0) {
  const response = await axios.get(
    `/api/images/similar/${route.params.id}?limit=${count}&offset=${offset}`
  );
  return response;
}

const pin = ref({});
onMounted(async () => {
  try {
    const data = await fetchPin(route.params.id);
    pin.value = data;
    console.log(data);
  } catch (error) {
    console.error('Failed to fetch pin data:', error);
  }
});

watch(
  () => route.params.id,
  async (newId, oldId) => {
    if (newId !== oldId) {
      try {
        const data = await fetchPin(newId);
        pin.value = data;
        console.log(data);
      } catch (error) {
        console.error('Failed to fetch pin data:', error);
      }
    }
  }
);
</script>

<template>
  <NavBar />
  <div :key="route.params.id" class="mx-auto p-10">
    <div class="flex flex-col md:flex-row gap-6 h-min">
      <div
        class="md:w-1/2 max-h-[70vh] rounded-xl border border-gray-300 p-4 flex flex-col"
      >
        <div class="flex-1 min-h-0 rounded-2xl flex flex-col">
          <PinActions :pin="pin" class="pb-2 pt-1" />

          <div
            class="flex-1 min-h-0 flex items-center justify-center overflow-hidden"
          >
            <img
              :alt="pin.title"
              :src="pin.url"
              :width="pin.width"
              :height="pin.height"
              class="max-w-full max-h-full object-contain rounded-lg"
            />
          </div>
        </div>

        <PinAuthor :user="pin.user" class="ml-4 text-lg mt-4"></PinAuthor>
      </div>

      <!-- Right Side: Pin Details -->
      <div class="md:w-2/3 space-y-4">
        <!-- <PinDetails :pin="pin" /> -->
        <PinComments :pin="pin" />
      </div>
    </div>
    <h3 class="text-lg font-bold mt-2 mb-4 ml-5">Similar Images</h3>
    <SentinelMasonryWall :fetch-pins="fetchSimilarPins" />
  </div>
</template>
