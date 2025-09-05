<script setup>
import NavBar from '@/components/NavBar.vue';
import LoginForm from '@/components/LoginForm.vue';
import AuthLayout from '@/components/AuthLayout.vue';
</script>

<template>
  <NavBar />
  <AuthLayout>
    <LoginForm />
  </AuthLayout>
</template>
