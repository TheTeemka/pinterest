<script setup>
import NavBar from '@/components/NavBar.vue';
import TagTabs from '@/components/TagTabs.vue';
import SentinelMasonryWall from '@/components/SentinelMasonryWall.vue';
import FixNavComponent from '@/components/FixNavComponent.vue';
import axios from 'axios';
import { ref } from 'vue';
const tabValue = ref(0);

async function fetchPins(limit, count) {
  const response = axios.get(`/api/images?limit=${limit}&offset=${count}`);
  return response;
}
</script>

<template>
  <FixNavComponent>
    <NavBar />
    <TagTabs
      :tabs="['all', 'fav', 'good']"
      :tabValue="tabValue"
      @update:tabValue="tabValue = $event"
      class="ml-10 text-lg"
    />
  </FixNavComponent>
  <div class="m-5 pt-20">
    <SentinelMasonryWall :fetchPins="fetchPins" />
  </div>
</template>
