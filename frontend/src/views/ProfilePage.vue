<script setup>
// import MasonryGrid from '@/components/MasonryGrid.vue';
import MassonryWall from '@/components/MasonryWall.vue';
import NavBar from '@/components/NavBar.vue';
import mockpins from '@/assets/pins';
</script>

<template>
  <NavBar />
  <div class="px-8">
    <div class="flex items-center">
      <h2 class="pl-20 py-6 text-3xl font-semibold flex-1">Your Saved pins</h2>
      <RouterLink
        to="/create"
        class="bg-blue-400 hover:bg-blue-600 text-white font-semibold py-2 px-4 rounded shadow transition-colors duration-200"
      >
        Create
      </RouterLink>
    </div>
    <MassonryWall
      :pins="mockpins"
      :gap="10"
      :column-width="150"
      :showText="false"
    />
    <!-- <MasonryGrid
      :pins="mockpins"
      :gap="10"
      :column-width="150"
      :showText="false"
    ></MasonryGrid> -->
  </div>
</template>
