<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue';

const isVisible = ref(true);
let lastScrollY = 0;

function handleScroll() {
  const currentScrollY = window.scrollY;
  if (currentScrollY > lastScrollY && currentScrollY > 100) {
    isVisible.value = false;
  } else if (currentScrollY < lastScrollY) {
    isVisible.value = true;
  }
  lastScrollY = currentScrollY;
}

onMounted(() => {
  window.addEventListener('scroll', handleScroll);
});

onBeforeUnmount(() => {
  window.removeEventListener('scroll', handleScroll);
});
</script>

<template>
  <nav
    :class="[
      'fixed top-0 w-full z-50 bg-white transition-transform duration-300',
      isVisible ? 'translate-y-0' : '-translate-y-full',
    ]"
  >
    <slot></slot>
  </nav>
</template>
