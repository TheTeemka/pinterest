<script setup>
import { ref } from 'vue';
import router from '@/router';
import axios from 'axios';
const name = ref('');
const email = ref('');
const password = ref('');
const error = ref('');

async function onSignUp() {
  if (!email.value || !password.value || !name.value) {
    error.value = 'Please fill in all fields.';
    return;
  }

  try {
    const response = await axios.post('api/auth/register', {
      name: name.value,
      email: email.value,
      password: password.value,
    });
    const data = response.data;
    if (data.error) {
      throw new Error(data.error);
    }

    sessionStorage.setItem('access_token', data.access_token);
    axios.defaults.headers.common['Authorization'] =
      `Bearer ${data.access_token}`;

    await router.push('/');
  } catch (e) {
    console.log({ e });
    error.value = e.response.data.error || 'Login failed';
  }
}
</script>

<template>
  <h1 class="text-2xl font-bold text-center mx-4 my-6">Welcome to Pinspire</h1>
  <form
    v-on:submit.prevent="onSignUp"
    class="space-y-8 w-full max-w-xs mx-auto"
  >
    <input
      v-model="name"
      type="name"
      placeholder="Name"
      class="w-full border-b rounded px-3 py-2"
      required
    />
    <input
      v-model="email"
      type="email"
      placeholder="Email"
      class="w-full border-b rounrded px-3 py-2"
      required
    />
    <input
      v-model="password"
      type="password"
      placeholder="Password"
      class="w-full border-b rounrded px-3 py-2"
      required
    />
    <button
      type="submit"
      class="w-full bg-blue-300 hover:bg-blue-500 text-white rounded py-2 font-semibold"
    >
      Sign Up
    </button>
    <p v-if="error" class="text-sm bg-red-400">{{ error }}</p>
  </form>
</template>
