import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import AdminView from '../views/AdminView.vue'
import { useUserInfoStore } from '@/stores/userInfo'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    // {
    //   path: '/about',
    //   name: 'about',
    //   component: () => import('../views/AboutView.vue'),
    // },
    {
      path: '/admin',
      name: 'admin',
      component: AdminView,
      meta: { requiresAdmin: true },
      redirect: '/admin/site',
      children: [
        {
          path: 'site',
          name: 'admin-site',
          component: () => import('../views/admin/SiteView.vue'),
        },
        {
          path: 'users',
          name: 'admin-users',
          component: () => import('../views/admin/UserListView.vue'),
        },
      ],
    },
    {
      path: '/questions',
      name: 'question-list',
      component: () => import('../views/question/QuestionListView.vue'),
    },
    {
      path: '/question/add',
      name: 'question-add',
      component: () => import('../views/question/QuestionAdd.vue'),
      meta: { requiresAdmin: true },
    },
    {
      path: '/question/:id',
      name: 'question-detail',
      component: () => import('../views/question/QuestionDetailView.vue'),
    },
    {
      path: '/question/submit/:id',
      name: 'question-submit',
      component: () => import('../views/question/QuestionSubmit.vue'),
      meta: { requiresLogin: true },
    },
    {
      path: '/question/submissions',
      name: 'question-submission-list',
      component: () => import('../views/question/QuestionSubmitList.vue'),
      meta: { requiresLogin: true },
    },
    // {
    //   path: '/user',
    //   name: 'user',
    //   component: () => import('../layouts/UserLayout.vue'),
    //   children: [
    //     {
    //       path: ':pathMatch(.*)*',
    //       name: 'user-not-found',
    //       component: () => import('../views/NotFoundView.vue'),
    //     }
    //   ]
    // },
    {
      path: '/user/login',
      name: 'login',
      component: () => import('../views/user/LoginView.vue'),
    },
    {
      path: '/user/register',
      name: 'register',
      component: () => import('../views/user/RegisterView.vue'),
    },
    {
      path: '/user/profile',
      name: 'profile',
      component: () => import('../views/user/ProfileView.vue'),
      meta: { requiresLogin: true },
    },

    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue'),
    },
  ],
})

// 路由守卫：需要登录的页面自动跳转到登录页并添加 redirect 参数
router.beforeEach(async (to, from, next) => {
  const userInfoStore = useUserInfoStore()
  await userInfoStore.fetchLoginUser()

  // 如果页面需要管理员权限
  if (to.meta.requiresAdmin) {
    if (!userInfoStore.isLoggedIn) {
      // 未登录，跳转到登录页并添加 redirect 参数
      next({
        path: '/user/login',
        query: { redirect: to.fullPath }
      })
    } else if (userInfoStore.userInfo?.role !== 'admin') {
      // 已登录但不是管理员
      next('/')
    } else {
      next()
    }
  } else if (to.meta.requiresLogin) {
    if (!userInfoStore.isLoggedIn) {
      next({
        path: '/user/login',
        query: { redirect: to.fullPath }
      })
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router
