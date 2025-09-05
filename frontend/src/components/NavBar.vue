<script setup>
import { RouterLink } from 'vue-router';
import { onMounted } from 'vue';
import { useUserStore } from '@/stores/user';
// import iconRaw from '@/assets/dropdown-select.svg?raw';

const userStore = useUserStore();

onMounted(() => {
  userStore.fetchUser();
});
</script>

<template>
  <nav>
    <div class="flex items-center justify-between p-6">
      <!-- Left Section -->
      <div class="flex items-center space-x-4">
        <RouterLink to="/" class="text-xl font-semibold text-gray-700">
          Pinterest Vue Clone
        </RouterLink>
      </div>

      <div v-if="userStore.userData" class="flex items-center cursor-pointer">
        <!-- <div class="h-5 w-5 hover:fill-gray-800'" v-html="iconRaw"></div> -->

        <RouterLink
          to="/profile"
          class="text-xl text-gray-700 font-semibold px-2"
        >
          {{ userStore.userData.name }}
        </RouterLink>
      </div>
      <div v-else class="flex items-center space-x-5">
        <RouterLink to="/signin" class="text-xl text-gray-700 font-semibold">
          Sign In
        </RouterLink>
        <RouterLink to="/signup" class="text-xl text-gray-700 font-semibold">
          Sign Up
        </RouterLink>
      </div>
    </div>
  </nav>
</template>
