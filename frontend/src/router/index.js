import { createRouter, createWebHistory } from 'vue-router';
import SignInPage from '@/views/SignInPage.vue';
import SignUpPage from '@/views/SignUpPage.vue';
import HomePage from '@/views/HomePage.vue';
import ProfilePage from '@/views/ProfilePage.vue';
import PinPage from '@/views/PinPage.vue';

const routes = [
  { path: '/signin', component: SignInPage },
  { path: '/profile', component: ProfilePage },
  { path: '/signup', component: SignUpPage },
  { path: '/pin/:id', component: PinPage },
  { path: '/', component: HomePage },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

export default router;
