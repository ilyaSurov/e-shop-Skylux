<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import QuickLeadForm from '@/components/forms/QuickLeadForm.vue'
import IconPhone from '@/components/icons/IconPhone.vue'
import IconCart from '@/components/icons/IconCart.vue'
import IconUser from '@/components/icons/IconUser.vue'
import IconMenu from '@/components/icons/IconMenu.vue'
import IconClose from '@/components/icons/IconClose.vue'

const cart = useCartStore()
const auth = useAuthStore()
const menuOpen = ref(false)
const leadOpen = ref(false)
const leadDone = ref(false)

const nav = [
  { to: { name: 'ceilings' }, label: 'Потолки' },
  { to: { name: 'materials' }, label: 'Материалы' },
  { to: { name: 'gallery' }, label: 'Работы' },
  { to: { name: 'calculator' }, label: 'Калькулятор' },
  { to: { name: 'blog' }, label: 'Блог' },
  { to: { name: 'about' }, label: 'О компании' },
  { to: { name: 'contacts' }, label: 'Контакты' },
]

function closeMenu() {
  menuOpen.value = false
}
function onLeadSuccess() {
  leadDone.value = true
}
</script>

<template>
  <header class="header">
    <div class="container header__inner">
      <RouterLink to="/" class="logo" @click="closeMenu">
        <span class="logo__mark" aria-hidden="true">☁</span>
        <span class="logo__text">Небеса</span>
      </RouterLink>

      <nav class="nav" :class="{ 'nav--open': menuOpen }" aria-label="Основное меню">
        <RouterLink
          v-for="item in nav"
          :key="item.label"
          :to="item.to"
          class="nav__link"
          @click="closeMenu"
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="header__actions">
        <a href="tel:+74951234567" class="header__phone">
          <IconPhone class="header__phone-icon" />
          <span class="header__phone-num">+7 (495) 123-45-67</span>
        </a>
        <RouterLink
          v-if="auth.isAuthenticated"
          to="/account"
          class="icon-btn account-link"
          aria-label="Личный кабинет"
          :title="auth.user?.email"
        >
          <IconUser />
        </RouterLink>
        <RouterLink
          v-else
          to="/account"
          class="header__login hide-mobile"
        >
          Войти
        </RouterLink>
        <RouterLink
          v-if="!auth.isAuthenticated"
          to="/account"
          class="icon-btn account-link show-mobile-only"
          aria-label="Войти"
        >
          <IconUser />
        </RouterLink>
        <RouterLink to="/cart" class="icon-btn cart-link" aria-label="Корзина">
          <IconCart />
          <span v-if="cart.totalCount" class="cart-badge">{{ cart.totalCount }}</span>
        </RouterLink>
        <BaseButton class="header__cta hide-mobile" @click="leadOpen = true">
          Заказать замер
        </BaseButton>
        <button
          type="button"
          class="icon-btn menu-toggle"
          :aria-expanded="menuOpen"
          aria-label="Меню"
          @click="menuOpen = !menuOpen"
        >
          <IconClose v-if="menuOpen" />
          <IconMenu v-else />
        </button>
      </div>
    </div>

    <BaseModal title="Быстрая заявка" :open="leadOpen" @close="leadOpen = false; leadDone = false">
      <p v-if="leadDone" class="modal-ok">Спасибо! Заявка принята.</p>
      <QuickLeadForm v-else @success="onLeadSuccess" />
    </BaseModal>
  </header>
</template>

<style scoped>
.header .container {
  max-width: min(1360px, 100%);
}

.header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  height: var(--header-height);
  background: rgba(247, 251, 255, 0.95);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid var(--color-border);
}

.header__inner {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  column-gap: 20px;
  height: var(--header-height);
}

.logo {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  color: var(--color-text);
  flex-shrink: 0;
  line-height: 1;
}

.logo__mark {
  font-size: 26px;
  line-height: 1;
}

.logo__text {
  font-family: var(--font-secondary);
  font-size: 22px;
  font-weight: 700;
  line-height: 1;
  white-space: nowrap;
}

.nav {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: nowrap;
  gap: clamp(10px, 1.1vw, 18px);
  min-width: 0;
}

.nav__link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text);
  font-size: clamp(13px, 1vw, 15px);
  font-weight: 500;
  line-height: 1.2;
  text-decoration: none;
  white-space: nowrap;
  padding: 6px 0;
  flex-shrink: 0;
}

.nav__link:hover {
  color: var(--color-primary-hover);
}

.nav__link.router-link-active {
  color: var(--color-primary);
}

.header__actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  flex-shrink: 0;
}

.header__phone {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  white-space: nowrap;
  padding: 8px 14px;
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text);
  text-decoration: none;
  font-weight: 600;
  font-size: 15px;
  line-height: 1;
  transition: background var(--transition);
}

.header__phone:hover {
  background: #dce8f5;
  color: var(--color-text);
}

.header__phone-icon {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  color: var(--color-primary);
}

.header__phone-num {
  white-space: nowrap;
}

.header__cta :deep(.btn) {
  white-space: nowrap;
  flex-shrink: 0;
  padding: 10px 16px;
  font-size: 14px;
  min-height: 42px;
}

.icon-btn {
  flex-shrink: 0;
  width: 44px;
  height: 44px;
  border: none;
  background: transparent;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text);
  position: relative;
}

.icon-btn :deep(svg) {
  width: 22px;
  height: 22px;
}

.cart-badge {
  position: absolute;
  top: 4px;
  right: 4px;
  background: var(--color-primary);
  color: #fff;
  font-size: 11px;
  min-width: 18px;
  height: 18px;
  border-radius: 9px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.cart-link,
.account-link {
  text-decoration: none;
}

.header__login {
  flex-shrink: 0;
  white-space: nowrap;
  font-weight: 600;
  font-size: 14px;
  color: var(--color-text);
  text-decoration: none;
  padding: 8px 12px;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  transition: background var(--transition), color var(--transition);
}

.header__login:hover {
  background: var(--color-surface);
  color: var(--color-primary);
}

.show-mobile-only {
  display: none;
}

.modal-ok {
  color: var(--color-success);
  text-align: center;
  padding: 24px;
}

.menu-toggle {
  display: none;
}

@media (max-width: 1200px) {
  .nav {
    gap: 10px;
  }

  .nav__link {
    font-size: 13px;
  }

  .header__phone {
    padding: 8px 10px;
    font-size: 14px;
  }
}

@media (max-width: 1024px) {
  .hide-mobile {
    display: none !important;
  }

  .show-mobile-only {
    display: inline-flex;
  }

  .header__phone {
    padding: 0;
    background: transparent;
    width: 44px;
    height: 44px;
    justify-content: center;
  }

  .header__phone-num {
    display: none;
  }

  .menu-toggle {
    display: inline-flex;
  }

  .header__inner {
    grid-template-columns: auto 1fr auto;
  }

  .nav {
    position: fixed;
    top: var(--header-height);
    left: 0;
    right: 0;
    bottom: 0;
    flex-direction: column;
    align-items: stretch;
    justify-content: flex-start;
    background: var(--color-bg);
    padding: 24px;
    gap: 4px;
    transform: translateX(100%);
    transition: transform var(--transition);
    z-index: 99;
  }

  .nav--open {
    transform: translateX(0);
  }

  .nav__link {
    font-size: 18px;
    padding: 14px 0;
    justify-content: flex-start;
    white-space: normal;
  }
}
</style>
