<script setup>
import AuthLayout from '@/components/AuthLayout.vue';
import NavBar from '@/components/NavBar.vue';
import RegistrationForm from '@/components/RegistrationForm.vue';
</script>

<template>
  <NavBar />
  <AuthLayout>
    <RegistrationForm />
  </AuthLayout>
</template>
