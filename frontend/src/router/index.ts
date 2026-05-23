import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior() {
    return { top: 0 }
  },
  routes: [
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      children: [
        { path: '', name: 'home', component: () => import('@/views/HomeView.vue'), meta: { title: 'Главная' } },
        { path: 'ceilings', name: 'ceilings', component: () => import('@/views/CeilingsCatalogView.vue'), meta: { title: 'Каталог потолков' } },
        { path: 'ceilings/:slug', name: 'ceiling-detail', component: () => import('@/views/CeilingDetailView.vue'), meta: { title: 'Потолок' } },
        { path: 'calculator', name: 'calculator', component: () => import('@/views/CalculatorView.vue'), meta: { title: 'Калькулятор' } },
        { path: 'gallery', name: 'gallery', component: () => import('@/views/GalleryView.vue'), meta: { title: 'Наши работы' } },
        { path: 'blog', name: 'blog', component: () => import('@/views/BlogListView.vue'), meta: { title: 'Блог' } },
        { path: 'blog/:slug', name: 'blog-post', component: () => import('@/views/BlogPostView.vue'), meta: { title: 'Статья' } },
        { path: 'materials', name: 'materials', component: () => import('@/views/MaterialsCatalogView.vue'), meta: { title: 'Расходные материалы' } },
        { path: 'materials/:slug', name: 'material-detail', component: () => import('@/views/MaterialDetailView.vue'), meta: { title: 'Товар' } },
        { path: 'cart', name: 'cart', component: () => import('@/views/CartView.vue'), meta: { title: 'Корзина' } },
        { path: 'checkout', name: 'checkout', component: () => import('@/views/CheckoutView.vue'), meta: { title: 'Оформление заказа' } },
        { path: 'order-success', name: 'order-success', component: () => import('@/views/OrderSuccessView.vue'), meta: { title: 'Заказ оформлен' } },
        { path: 'about', name: 'about', component: () => import('@/views/AboutView.vue'), meta: { title: 'О компании' } },
        { path: 'contacts', name: 'contacts', component: () => import('@/views/ContactsView.vue'), meta: { title: 'Контакты' } },
        { path: 'faq', name: 'faq', component: () => import('@/views/FaqView.vue'), meta: { title: 'FAQ' } },
        { path: 'account', name: 'account', component: () => import('@/views/AccountView.vue'), meta: { title: 'Личный кабинет' } },
        { path: 'privacy', name: 'privacy', component: () => import('@/views/PrivacyView.vue'), meta: { title: 'Политика конфиденциальности' } },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { title: '404' } },
  ],
})

router.afterEach((to) => {
  const title = (to.meta.title as string) ?? 'Небеса'
  document.title = `${title} | Небеса`
})

export default router
